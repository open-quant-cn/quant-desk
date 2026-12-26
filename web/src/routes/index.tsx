import { createFileRoute } from "@tanstack/react-router";

export const Route = createFileRoute("/")({ component: Home });

function Home() {
	return (
		<main className="grid min-h-svh place-items-center bg-zinc-50 text-zinc-950">
			<h1 className="font-semibold text-3xl tracking-tight">Quant Desk</h1>
		</main>
	);
}
