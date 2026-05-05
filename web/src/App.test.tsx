import { expect, test } from 'vitest';
import { render, screen } from '@testing-library/react';
import { MemoryRouter } from 'react-router';
import { http, HttpResponse } from 'msw';
import { server } from './test/server';
import { App } from './App';

test('should render App component and show login when unauthenticated', async () => {
  server.use(
    http.get('/api/session', () => HttpResponse.json({}, { status: 401 })),
  );
  render(<MemoryRouter><App /></MemoryRouter>);

  expect(await screen.findByText('Top Security File System')).toBeInTheDocument();
});
