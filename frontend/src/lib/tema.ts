import { Tema } from "@/lib/api"

// TemaEfectivo es cómo se ve la interfaz, ya resuelto: claro u oscuro.
export type TemaEfectivo = "claro" | "oscuro"

// temaEfectivo resuelve el tema elegido: si es el del sistema, el que el
// sistema usa en ese momento.
export function temaEfectivo(tema: Tema, sistemaOscuro: boolean): TemaEfectivo {
  switch (tema) {
    case Tema.TemaClaro:
      return "claro"
    case Tema.TemaOscuro:
      return "oscuro"
    default:
      return sistemaOscuro ? "oscuro" : "claro"
  }
}

// CLAVE_TEMA identifica, en el almacenamiento del navegador, el último tema que
// Go reportó. Es solo una copia para pintar sin esperar: el tema que manda
// vive en el archivo de configuración local. index.html la lee antes del primer
// dibujo, con la misma regla que temaEfectivo; si cambia uno, cambia el otro.
const CLAVE_TEMA = "classer.tema"

export function temaRecordado(): Tema {
  try {
    return (localStorage.getItem(CLAVE_TEMA) as Tema | null) ?? Tema.TemaSistema
  } catch {
    // Sin almacenamiento (o con él bloqueado) se usa el del sistema.
    return Tema.TemaSistema
  }
}

export function recordarTema(tema: Tema): void {
  try {
    localStorage.setItem(CLAVE_TEMA, tema)
  } catch {
    // Sin almacenamiento no hay copia: se pintará cuando Go responda.
  }
}

// aplicarTema deja la página en el tema indicado. La clase `dark` del elemento
// raíz es la que activa las variables del tema oscuro (ver index.css).
export function aplicarTema(efectivo: TemaEfectivo): void {
  document.documentElement.classList.toggle("dark", efectivo === "oscuro")
}
