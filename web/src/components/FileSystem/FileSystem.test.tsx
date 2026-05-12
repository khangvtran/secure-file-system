import { expect, test, vi } from 'vitest';
import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { createMemoryRouter, RouterProvider } from 'react-router';
import { http, HttpResponse } from 'msw';
import { server } from '../../test/server';
import FileSystem from './FileSystem';

function renderAtPath(path: string) {
    const router = createMemoryRouter(
        [{ path: '/files/*', element: <FileSystem logout={() => {}} logoutError="" /> }],
        { initialEntries: [path] },
    );
    return render(<RouterProvider router={router} />);
}

test('breadcrumbs show root only at root path', async () => {
    server.use(
        http.get('/api/files/', () =>
            HttpResponse.json({ contents: [] }),
        ),
    );

    renderAtPath('/files/');

    expect(await screen.findByText('root')).toBeInTheDocument();
    // root is the last (only) segment — rendered as non-link span
    expect(screen.queryByRole('link', { name: 'root' })).toBeNull();
});

test('breadcrumbs render each path segment', async () => {
    server.use(
        http.get('/api/files/web/src', () =>
            HttpResponse.json({ contents: [] }),
        ),
    );

    renderAtPath('/files/web/src');

    expect(await screen.findByText('root')).toBeInTheDocument();
    expect(screen.getByText('web')).toBeInTheDocument();
    expect(screen.getByText('src')).toBeInTheDocument();
});

test('parent segments are links, current segment is not', async () => {
    server.use(
        http.get('/api/files/web/src', () =>
            HttpResponse.json({ contents: [] }),
        ),
    );

    renderAtPath('/files/web/src');

    await screen.findByText('root');

    expect(screen.getByRole('link', { name: 'root' })).toBeInTheDocument();
    expect(screen.getByRole('link', { name: 'web' })).toBeInTheDocument();
    expect(screen.queryByRole('link', { name: 'src' })).toBeNull();
});

test('clicking a breadcrumb link navigates to that path', async () => {
    server.use(
        http.get('/api/files/web/src', () =>
            HttpResponse.json({ contents: [] }),
        ),
        http.get('/api/files/web', () =>
            HttpResponse.json({ contents: [{ name: 'src', type: 'dir', size: 0 }] }),
        ),
    );

    renderAtPath('/files/web/src');
    await screen.findByText('root');

    await userEvent.click(screen.getByRole('link', { name: 'web' }));

    // after navigating to /files/web, 'src' should appear in the table
    expect(await screen.findByText('src')).toBeInTheDocument();
    // breadcrumb: root / web — web is now the last segment (non-link)
    expect(screen.queryByRole('link', { name: 'web' })).toBeNull();
});

// Fixture designed so name-sort order ≠ size-sort order:
//   Name asc (JS string compare 'B'=66 < 'a'=97 < 'c'=99): Banana, apple, cherry
//   Size asc: Banana(50), cherry(100), apple(200)
const entries = [
    { name: 'apple', type: 'file', size: 200 },
    { name: 'Banana', type: 'dir', size: 50 },
    { name: 'cherry', type: 'file', size: 100 },
];

const getDataRows = () => screen.getAllByRole('row').slice(1);

// --- Render ---

test('entries fetched from API appear in the table', async () => {
    server.use(http.get('/api/files/', () => HttpResponse.json({ contents: entries })));

    renderAtPath('/files/');

    expect(await screen.findByText('apple')).toBeInTheDocument();
    expect(screen.getByText('Banana')).toBeInTheDocument();
    expect(screen.getByText('cherry')).toBeInTheDocument();
});

test('API error shows error message', async () => {
    server.use(
        http.get('/api/files/', () => new HttpResponse('permission denied', { status: 403 })),
    );

    renderAtPath('/files/');

    expect(
        await screen.findByText(/error while getting directory content/i),
    ).toBeInTheDocument();
});

// --- Filter ---

test('typing alone does not filter entries', async () => {
    const user = userEvent.setup();
    server.use(http.get('/api/files/', () => HttpResponse.json({ contents: entries })));

    renderAtPath('/files/');
    await screen.findByText('apple');

    await user.type(screen.getByPlaceholderText(/filter table by name/i), 'apple');

    // appliedFilter is still "" — all entries remain visible
    expect(screen.getByText('cherry')).toBeInTheDocument();
    expect(screen.getByText('Banana')).toBeInTheDocument();
});

test('clicking Filter button applies the filter', async () => {
    const user = userEvent.setup();
    server.use(http.get('/api/files/', () => HttpResponse.json({ contents: entries })));

    renderAtPath('/files/');
    await screen.findByText('apple');

    await user.type(screen.getByPlaceholderText(/filter table by name/i), 'apple');
    await user.click(screen.getByRole('button', { name: /^filter$/i }));

    expect(screen.getByText('apple')).toBeInTheDocument();
    expect(screen.queryByText('cherry')).toBeNull();
    expect(screen.queryByText('Banana')).toBeNull();
});

test('pressing Enter applies the filter', async () => {
    const user = userEvent.setup();
    server.use(http.get('/api/files/', () => HttpResponse.json({ contents: entries })));

    renderAtPath('/files/');
    await screen.findByText('apple');

    await user.type(screen.getByPlaceholderText(/filter table by name/i), 'apple');
    await user.keyboard('{Enter}');

    expect(screen.getByText('apple')).toBeInTheDocument();
    expect(screen.queryByText('cherry')).toBeNull();
});

test('filter is case-insensitive', async () => {
    const user = userEvent.setup();
    server.use(http.get('/api/files/', () => HttpResponse.json({ contents: entries })));

    renderAtPath('/files/');
    await screen.findByText('apple');

    // "banana" (all lowercase) must match "Banana" (mixed case)
    await user.type(screen.getByPlaceholderText(/filter table by name/i), 'banana');
    await user.click(screen.getByRole('button', { name: /^filter$/i }));

    expect(screen.getByText('Banana')).toBeInTheDocument();
    expect(screen.queryByText('apple')).toBeNull();
    expect(screen.queryByText('cherry')).toBeNull();
});

test('no filter match leaves only the header row', async () => {
    const user = userEvent.setup();
    server.use(http.get('/api/files/', () => HttpResponse.json({ contents: entries })));

    renderAtPath('/files/');
    await screen.findByText('apple');

    await user.type(screen.getByPlaceholderText(/filter table by name/i), 'xyz');
    await user.click(screen.getByRole('button', { name: /^filter$/i }));

    expect(screen.getAllByRole('row')).toHaveLength(1);
});

// --- Sort ---

test('clicking Name header sorts entries ascending', async () => {
    const user = userEvent.setup();
    server.use(http.get('/api/files/', () => HttpResponse.json({ contents: entries })));

    renderAtPath('/files/');
    await screen.findByText('apple');

    await user.click(screen.getByRole('button', { name: 'Name' }));

    const rows = getDataRows();
    expect(rows[0]).toHaveTextContent('Banana');
    expect(rows[1]).toHaveTextContent('apple');
    expect(rows[2]).toHaveTextContent('cherry');
});

test('clicking Name header a second time sorts descending', async () => {
    const user = userEvent.setup();
    server.use(http.get('/api/files/', () => HttpResponse.json({ contents: entries })));

    renderAtPath('/files/');
    await screen.findByText('apple');

    await user.click(screen.getByRole('button', { name: 'Name' }));
    await user.click(screen.getByRole('button', { name: 'Name' }));

    const rows = getDataRows();
    expect(rows[0]).toHaveTextContent('cherry');
    expect(rows[1]).toHaveTextContent('apple');
    expect(rows[2]).toHaveTextContent('Banana');
});

test('clicking a different column resets to ascending', async () => {
    const user = userEvent.setup();
    server.use(http.get('/api/files/', () => HttpResponse.json({ contents: entries })));

    renderAtPath('/files/');
    await screen.findByText('apple');

    await user.click(screen.getByRole('button', { name: 'Name' })); // name asc
    await user.click(screen.getByRole('button', { name: 'Size (bytes)' })); // switch → size asc

    // Size asc: Banana(50), cherry(100), apple(200) — differs from name-asc order
    const rows = getDataRows();
    expect(rows[0]).toHaveTextContent('Banana');
    expect(rows[1]).toHaveTextContent('cherry');
    expect(rows[2]).toHaveTextContent('apple');
});

// --- Navigation ---

test('clicking a directory entry navigates into it', async () => {
    const user = userEvent.setup();
    server.use(
        http.get('/api/files/', () => HttpResponse.json({ contents: entries })),
        http.get('/api/files/Banana', () =>
            HttpResponse.json({ contents: [{ name: 'inside.txt', type: 'file', size: 10 }] }),
        ),
    );

    renderAtPath('/files/');
    await screen.findByText('apple');

    await user.click(screen.getByRole('button', { name: 'Banana' }));

    expect(await screen.findByText('inside.txt')).toBeInTheDocument();
});

// --- Logout ---

test('logout button calls the logout prop', async () => {
    const user = userEvent.setup();
    const logout = vi.fn();
    server.use(http.get('/api/files/', () => HttpResponse.json({ contents: [] })));

    const router = createMemoryRouter(
        [{ path: '/files/*', element: <FileSystem logout={logout} logoutError="" /> }],
        { initialEntries: ['/files/'] },
    );
    render(<RouterProvider router={router} />);
    await screen.findByText('root');

    await user.click(screen.getByRole('button', { name: /log out/i }));

    expect(logout).toHaveBeenCalledOnce();
});
