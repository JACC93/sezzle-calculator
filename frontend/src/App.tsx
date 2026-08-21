import { useState } from 'react';
import './App.css';

const operadores: Record<string, string> = {
  add: '+',
  subtract: '-',
  multiply: '×',
  divide: '÷',
  power: '^',
  percent: '%',
};

export default function App() {
  const [visualizar, setVisualizar] = useState('0');
  const [error, setError] = useState<string | null>(null);

  const gestionarDigitos = (digit: string) => {
    setError(null);
    if (visualizar === '0') {
      setVisualizar(digit);
    } else {
      setVisualizar(visualizar + digit);
    }
  };

  const gestionarOperacion = (opKey: string) => {
    setError(null);
    const simbolo = operadores[opKey] || opKey;

    if (visualizar.endsWith(' ')) {
      setVisualizar(visualizar.slice(0, -3) + ` ${simbolo} `);
    } else {
      setVisualizar(`${visualizar} ${simbolo} `);
    }
  };

  const gestionarDecimal = () => {
    setError(null);
    const partes = visualizar.split(' ');
    const ultimoTermino = partes[partes.length - 1];

    if (!ultimoTermino.includes('.')) {
      setVisualizar(visualizar + '.');
    }
  };

  const gestionarRaiz = async () => {
    setError(null);
    const partes = visualizar.split(' ');
    const ultimoNumero = parseFloat(partes[partes.length - 1]);

    if (isNaN(ultimoNumero)) return;

    try {
      const res = await fetch('http://localhost:8092/api/calculate', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          numero1: ultimoNumero,
          numero2: 0,
          operacion: 'sqrt',
        }),
      });

      const data = await res.json();

      if (!res.ok || data.error) {
        setError(data.error || 'Error en la operación');
      } else {
        // Reemplaza el último número por el resultado de su raíz
        partes[partes.length - 1] = String(data.resultado);
        setVisualizar(partes.join(' '));
      }
    } catch {
      setError('Sin conexión con el servidor Go');
    }
  };

  const gestionarBorrar = () => {
    setError(null);
    if (visualizar.length <= 1) {
      setVisualizar('0');
      return;
    }
    if (visualizar.endsWith(' ')) {
      setVisualizar(visualizar.slice(0, -3));
    } else {
      setVisualizar(visualizar.slice(0, -1));
    }
  };

  const calcular = async () => {
    setError(null);
    if (!visualizar || visualizar === '0') return;

    try {
      const res = await fetch('http://localhost:8092/api/calculate', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          expresion: visualizar,
        }),
      });

      const data = await res.json();

      if (!res.ok || data.error) {
        setError(data.error || 'Error al calcular');
      } else {
        setVisualizar(String(data.resultado));
      }
    } catch {
      setError('Sin conexión con el servidor Go');
    }
  };

  const limpiar = () => {
    setVisualizar('0');
    setError(null);
  };

  return (
      <div className="calculator-container">
        <h2 className="calculator-title">Proyecto calculadora</h2>

        <div className="display">{visualizar}</div>

        {error && <div className="error-message">{error}</div>}

        <div className="button-grid">
          {/* Fila 1 */}
          <button onClick={limpiar} style={{ gridColumn: 'span 2' }} className="btn-clear">CA</button>
          <button onClick={gestionarBorrar} className="btn-action">⌫</button>
          <button onClick={gestionarRaiz} className="btn-action">√</button>

          {/* Fila 2 */}
          <button onClick={() => gestionarDigitos('7')} className="btn-dark">7</button>
          <button onClick={() => gestionarDigitos('8')} className="btn-dark">8</button>
          <button onClick={() => gestionarDigitos('9')} className="btn-dark">9</button>
          <button onClick={() => gestionarOperacion('divide')} className="btn-operator">÷</button>

          {/* Fila 3 */}
          <button onClick={() => gestionarDigitos('4')} className="btn-dark">4</button>
          <button onClick={() => gestionarDigitos('5')} className="btn-dark">5</button>
          <button onClick={() => gestionarDigitos('6')} className="btn-dark">6</button>
          <button onClick={() => gestionarOperacion('multiply')} className="btn-operator">×</button>

          {/* Fila 4 */}
          <button onClick={() => gestionarDigitos('1')} className="btn-dark">1</button>
          <button onClick={() => gestionarDigitos('2')} className="btn-dark">2</button>
          <button onClick={() => gestionarDigitos('3')} className="btn-dark">3</button>
          <button onClick={() => gestionarOperacion('subtract')} className="btn-operator">-</button>

          {/* Fila 5 */}
          <button onClick={() => gestionarDigitos('0')} style={{ gridColumn: 'span 2' }} className="btn-dark">0</button>
          <button onClick={gestionarDecimal} className="btn-dark">.</button>
          <button onClick={() => gestionarOperacion('add')} className="btn-operator">+</button>

          {/* Fila final */}
          <button onClick={calcular} className="btn-equal" style={{ gridColumn: 'span 2' }}>=</button>
          <button onClick={() => gestionarOperacion('power')} className="btn-action">xʸ</button>
          <button onClick={() => gestionarOperacion('percent')} className="btn-action">%</button>
        </div>
      </div>
  );
}