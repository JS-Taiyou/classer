import { EmptyState } from "@/components/EmptyState"

// PorHacerPage ocupa el lugar de las secciones que todavía no se construyen.
// El orden de construcción está en docs/SPEC.md.
export function PorHacerPage({ titulo }: { titulo: string }) {
  return (
    <div className="flex flex-col gap-4">
      <header className="flex items-center justify-between gap-4">
        <div>
          <h1 className="text-xl font-semibold">{titulo}</h1>
          <p className="text-sm text-muted-foreground">Forma parte de un hito posterior del plan de construcción.</p>
        </div>
      </header>
      <EmptyState
        titulo={`«${titulo}» todavía no está construido`}
        descripcion="Esta sección forma parte de un hito posterior. El orden y el detalle de cada uno están en docs/SPEC.md."
      />
    </div>
  )
}
