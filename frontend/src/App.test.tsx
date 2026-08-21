import { render, screen, fireEvent, waitFor } from '@testing-library/react';
import { describe, it, expect, vi, beforeEach } from 'vitest';
import App from './App';

describe('App Calculadora - Suite Completa', () => {
    beforeEach(() => {
        vi.restoreAllMocks();
    });

    it('renderiza el título e inicializa el display en 0', () => {
        const { container } = render(<App />);
        const display = container.querySelector('.display');

        expect(screen.getByText('Proyecto calculadora')).toBeInTheDocument();
        expect(display).toHaveTextContent('0');
    });

    it('concatena números y operadores en pantalla', () => {
        const { container } = render(<App />);
        const display = container.querySelector('.display');

        fireEvent.click(screen.getByText('1'));
        fireEvent.click(screen.getByText('+'));
        fireEvent.click(screen.getByText('2'));

        expect(display).toHaveTextContent('1 + 2');
    });

    it('gestiona el uso del punto decimal y evita duplicados', () => {
        const { container } = render(<App />);
        const display = container.querySelector('.display');

        fireEvent.click(screen.getByText('5'));
        fireEvent.click(screen.getByText('.'));
        fireEvent.click(screen.getByText('.')); // Segundo punto ignorado
        fireEvent.click(screen.getByText('2'));

        expect(display).toHaveTextContent('5.2');
    });

    it('borra caracteres de uno en uno con el botón ⌫', () => {
        const { container } = render(<App />);
        const display = container.querySelector('.display');

        fireEvent.click(screen.getByText('1'));
        fireEvent.click(screen.getByText('2'));
        fireEvent.click(screen.getByText('⌫'));

        expect(display).toHaveTextContent('1');
    });

    it('limpia la pantalla al presionar CA', () => {
        const { container } = render(<App />);
        const display = container.querySelector('.display');

        fireEvent.click(screen.getByText('5'));
        fireEvent.click(screen.getByText('CA'));

        expect(display).toHaveTextContent('0');
    });

    it('evalúa una expresión con el backend al presionar =', async () => {
        const { container } = render(<App />);
        const display = container.querySelector('.display');

        globalThis.fetch = vi.fn().mockResolvedValue({
            ok: true,
            json: async () => ({ resultado: 6 }),
        } as Response);

        fireEvent.click(screen.getByText('1'));
        fireEvent.click(screen.getByText('+'));
        fireEvent.click(screen.getByText('2'));
        fireEvent.click(screen.getByText('+'));
        fireEvent.click(screen.getByText('3'));
        fireEvent.click(screen.getByText('='));

        await waitFor(() => {
            expect(display).toHaveTextContent('6');
        });
    });

    it('calcula la raíz cuadrada individualmente', async () => {
        const { container } = render(<App />);
        const display = container.querySelector('.display');
        globalThis.fetch = vi.fn().mockResolvedValue({
            ok: true,
            json: async () => ({ resultado: 4 }),
        } as Response);

        fireEvent.click(screen.getByText('1'));
        fireEvent.click(screen.getByText('6'));
        fireEvent.click(screen.getByText('√'));

        await waitFor(() => {
            expect(display).toHaveTextContent('4');
        });
    });

    it('muestra un mensaje de error si falla la conexión con Go', async () => {
        render(<App />);

        globalThis.fetch = vi.fn().mockResolvedValue(new Error('Sin conexión'));

        fireEvent.click(screen.getByText('5'));
        fireEvent.click(screen.getByText('+'));
        fireEvent.click(screen.getByText('5'));
        fireEvent.click(screen.getByText('='));

        await waitFor(() => {
            expect(screen.getByText('Sin conexión con el servidor Go')).toBeInTheDocument();
        });
    });
});