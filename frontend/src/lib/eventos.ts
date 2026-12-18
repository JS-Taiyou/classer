// CAMBIO_DE_HORARIO se avisa cuando se guardan datos que pueden cambiar qué
// clases del mismo profesor se pisan: hoy, las fechas de un ciclo, o borrar un
// grupo. El aviso de colisiones sin resolver lo escucha para volver a
// consultarlo sin esperar a que el usuario cambie de página.
export const CAMBIO_DE_HORARIO = "classer:horario-cambiado"

export const avisarCambioDeHorario = () => window.dispatchEvent(new Event(CAMBIO_DE_HORARIO))
