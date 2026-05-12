import { expect, test, vi } from 'vitest';
import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { http, HttpResponse } from 'msw';
import { server } from '../../test/server';
import Login from './Login';

test('renders heading, username input, password input, and submit button', () => {
    const { container } = render(<Login onLogin={() => {}} />);

    expect(screen.getByRole('heading', { name: /top security file system/i })).toBeInTheDocument();
    expect(screen.getByRole('textbox')).toBeInTheDocument();
    expect(container.querySelector('input[type="password"]')).toBeInTheDocument();
    expect(screen.getByRole('button', { name: /submit/i })).toBeInTheDocument();
    expect(screen.queryByRole('alert')).toBeNull();
});

test('successful login calls onLogin', async () => {
    const user = userEvent.setup();
    const onLogin = vi.fn();
    server.use(http.post('/api/login', () => HttpResponse.json({}, { status: 200 })));

    const { container } = render(<Login onLogin={onLogin} />);

    await user.type(screen.getByRole('textbox'), 'alice');
    await user.type(container.querySelector('input[type="password"]')!, 'secret');
    await user.click(screen.getByRole('button', { name: /submit/i }));

    expect(onLogin).toHaveBeenCalledOnce();
});

test('server error response shows error message from server', async () => {
    const user = userEvent.setup();
    server.use(
        http.post('/api/login', () => new HttpResponse('Invalid credentials', { status: 401 })),
    );

    const { container } = render(<Login onLogin={() => {}} />);

    await user.type(screen.getByRole('textbox'), 'alice');
    await user.type(container.querySelector('input[type="password"]')!, 'wrong');
    await user.click(screen.getByRole('button', { name: /submit/i }));

    expect(await screen.findByText('Invalid credentials')).toBeInTheDocument();
});

test('network failure shows fallback error message', async () => {
    const user = userEvent.setup();
    server.use(http.post('/api/login', () => HttpResponse.error()));

    const { container } = render(<Login onLogin={() => {}} />);

    await user.type(screen.getByRole('textbox'), 'alice');
    await user.type(container.querySelector('input[type="password"]')!, 'secret');
    await user.click(screen.getByRole('button', { name: /submit/i }));

    expect(
        await screen.findByText(/an error occurred while logging in/i),
    ).toBeInTheDocument();
});
