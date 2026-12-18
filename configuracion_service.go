package main

import (
	"context"

	"github.com/JS-Taiyou/classer/internal/domain"
)

// ConfiguracionService expone los ajustes globales de la institución: aplican a
// todas las sedes.
type ConfiguracionService struct {
	conexion *conexion
}

// ConfiguracionEntrada son los campos editables de los ajustes globales.
type ConfiguracionEntrada struct {
	DuracionCicloPorDefecto string `json:"duracionCicloPorDefecto"`
	MaximoHorasProfesor     int    `json:"maximoHorasProfesor"`
	MargenEntreSedesMin     int    `json:"margenEntreSedesMin"`
}

// aConfiguracion convierte la entrada en el modelo, ya normalizado.
func (e ConfiguracionEntrada) aConfiguracion() domain.Configuracion {
	cfg := domain.Configuracion{
		ID:                      domain.IDConfiguracion,
		DuracionCicloPorDefecto: domain.DuracionCiclo(e.DuracionCicloPorDefecto),
		MaximoHorasProfesor:     e.MaximoHorasProfesor,
		MargenEntreSedesMin:     e.MargenEntreSedesMin,
	}
	cfg.Normalizar()
	return cfg
}

// Obtener devuelve los ajustes globales.
func (s *ConfiguracionService) Obtener(ctx context.Context) (domain.Configuracion, error) {
	st, err := s.conexion.tiendaOError()
	if err != nil {
		return domain.Configuracion{}, err
	}
	ctx, cancel := contextoDeLlamada(ctx)
	defer cancel()
	cfg, err := st.Configuracion(ctx)
	return cfg, errorAPI(err)
}

// Guardar guarda los ajustes globales y devuelve como quedaron.
func (s *ConfiguracionService) Guardar(ctx context.Context, entrada ConfiguracionEntrada) (domain.Configuracion, error) {
	st, err := s.conexion.tiendaOError()
	if err != nil {
		return domain.Configuracion{}, err
	}
	cfg := entrada.aConfiguracion()
	if errs := cfg.Validar(); !errs.Valida() {
		return domain.Configuracion{}, errorAPI(errs)
	}
	ctx, cancel := contextoDeLlamada(ctx)
	defer cancel()
	if err := st.GuardarConfiguracion(ctx, &cfg); err != nil {
		return domain.Configuracion{}, errorAPI(err)
	}
	guardada, err := st.Configuracion(ctx)
	return guardada, errorAPI(err)
}
