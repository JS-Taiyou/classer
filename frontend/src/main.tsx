import React from 'react'
import ReactDOM from 'react-dom/client'
import App from './App'
import './index.css'
import { TemaService } from "@/lib/api"
import { aplicarTema, recordarTema, temaEfectivo, temaRecordado } from "@/lib/tema"

// arrancar dibuja la aplicación con el tema que Go tiene guardado, que manda
// sobre la copia que aplicó index.html. Es una llamada local, y la interfaz ya
// esperaba la del estado de la conexión antes de mostrar nada definitivo.
async function arrancar() {
  let tema = temaRecordado()
  try {
    tema = await TemaService.Obtener()
  } catch {
    // Sin backend (la interfaz sola, con Vite) se queda con el último recordado.
  }
  recordarTema(tema)
  aplicarTema(temaEfectivo(tema, window.matchMedia("(prefers-color-scheme: dark)").matches))

  ReactDOM.createRoot(document.getElementById('root') as HTMLElement).render(
    <React.StrictMode>
      <App temaInicial={tema} />
    </React.StrictMode>,
  )
}

void arrancar()
