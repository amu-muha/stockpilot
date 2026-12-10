import { describe, expect, it } from 'vitest';
import { render, screen, fireEvent } from '@testing-library/react';
import { MemoryRouter } from 'react-router-dom';
import { AuthProvider } from './context/AuthContext';
import { LoginPage } from './pages/LoginPage';

describe('LoginPage', () => {
  it('renders sign in form and toggles to registration', () => {
    render(
      <AuthProvider>
        <MemoryRouter>
          <LoginPage />
        </MemoryRouter>
      </AuthProvider>
    );

    expect(screen.getByText('StockPilot')).toBeTruthy();
    expect(screen.getByText('Sign in to your account')).toBeTruthy();

    fireEvent.click(screen.getByText('Register'));
    expect(screen.getByText('Create a staff account')).toBeTruthy();
  });
});

