import { expect, test } from 'vitest';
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
