import { Link } from "@tanstack/react-router";
import { ArrowDown, ArrowUp, GripVertical, PinOff } from "lucide-react";
import {
	type PointerEvent,
	useCallback,
	useEffect,
	useId,
	useRef,
	useState,
} from "react";
import { SourceAvatar } from "#/components/SourceAvatar";
import { Button, buttonVariants } from "#/components/ui/button";
import { Skeleton } from "#/components/ui/skeleton";
import {
	type SourcePins,
	useReplaceSourcePins,
	useSourcePins,
} from "#/hooks/queries/useSourcePins";
import { isApiError } from "#/lib/api";

type Drag = {
	id: string;
	pointerId: number;
	ready: boolean;
	timer?: ReturnType<typeof setTimeout>;
	handle: HTMLElement;
};
export function PinnedSources({
	collapsed,
	path,
	onClose,
}: {
	collapsed: boolean;
	path: string;
	onClose?: () => void;
}) {
	const helpId = useId();
	const pins = useSourcePins();
	const save = useReplaceSourcePins();
	const [draft, setDraft] = useState<SourcePins | null>(null);
	const [notice, setNotice] = useState("");
	const [reloading, setReloading] = useState(false);
	const [dragging, setDragging] = useState<string | null>(null);
	const drag = useRef<Drag | null>(null);
	const list = useRef<HTMLDivElement>(null);
	const sources = draft?.sources ?? pins.data?.sources ?? [];
	const busy = save.isPending || reloading;
	const stopDrag = useCallback(() => {
		const current = drag.current;
		drag.current = null;
		if (current?.timer) clearTimeout(current.timer);
		if (current?.handle.hasPointerCapture?.(current.pointerId))
			current.handle.releasePointerCapture(current.pointerId);
		setDragging(null);
	}, []);
	useEffect(() => {
		window.addEventListener("blur", stopDrag);
		return () => {
			window.removeEventListener("blur", stopDrag);
			if (drag.current?.timer) clearTimeout(drag.current.timer);
		};
	}, [stopDrag]);
	const move = (id: string, targetId: string) =>
		setDraft((current) => {
			if (!current || busy) return current;
			const next = [...current.sources];
			const from = next.findIndex((s) => s.id === id);
			const to = next.findIndex((s) => s.id === targetId);
			if (from < 0 || to < 0 || from === to) return current;
			const [source] = next.splice(from, 1);
			next.splice(to, 0, source);
			return { ...current, sources: next };
		});
	const startDrag = (event: PointerEvent<HTMLButtonElement>, id: string) => {
		if (busy || drag.current || event.button !== 0) return;
		const current: Drag = {
			id,
			pointerId: event.pointerId,
			ready: event.pointerType !== "touch",
			handle: event.currentTarget,
		};
		drag.current = current;
		event.currentTarget.setPointerCapture?.(event.pointerId);
		if (current.ready) setDragging(id);
		else
			current.timer = setTimeout(() => {
				if (drag.current === current) {
					current.ready = true;
					setDragging(id);
				}
			}, 350);
	};
	const dragMove = (event: PointerEvent<HTMLDivElement>) => {
		const current = drag.current;
		if (!current || event.pointerId !== current.pointerId || !current.ready)
			return;
		const bounds = list.current?.getBoundingClientRect();
		if (bounds && list.current) {
			if (event.clientY < bounds.top + 32) list.current.scrollTop -= 16;
			else if (event.clientY > bounds.bottom - 32) list.current.scrollTop += 16;
		}
		const target =
			document.elementFromPoint?.(event.clientX, event.clientY) ??
			(event.target as Element);
		const row = target.closest<HTMLElement>("[data-pin-id]");
		if (row && list.current?.contains(row) && row.dataset.pinId)
			move(current.id, row.dataset.pinId);
	};
	const persist = () => {
		if (!draft || busy) return;
		stopDrag();
		setNotice("");
		save.mutate(
			{ sourceIds: sources.map((s) => s.id), revision: draft.revision },
			{
				onSuccess: () => setDraft(null),
				onError: async (error) => {
					if (isApiError(error) && error.code === "SOURCE_PINS_STALE") {
						setNotice(
							"Pinned Sources changed on another device. Loading the latest collection; edit it again.",
						);
						setDraft(null);
						setReloading(true);
						await pins.refetch();
						setReloading(false);
					} else
						setNotice(
							"Could not save pinned Sources. Your draft is kept; try Save again.",
						);
				},
			},
		);
	};
	if (collapsed && draft)
		return (
			<section aria-label="Pinned Sources" className="mt-10">
				<p className="sr-only">
					Expand the sidebar to continue editing pinned Sources.
				</p>
			</section>
		);
	return (
		<section
			aria-label="Pinned Sources"
			className="mt-10 flex min-h-0 flex-col gap-3 overflow-hidden"
		>
			<div className="flex shrink-0 items-center justify-between gap-1 px-3">
				<h2
					className={
						collapsed
							? "sr-only"
							: "text-[10px] font-bold tracking-widest text-muted-foreground"
					}
				>
					PINNED SOURCES
				</h2>
				{!collapsed && !draft && !busy && !pins.isError && !!sources.length && (
					<Button
						variant="ghost"
						size="xs"
						aria-label="Edit pinned sources"
						onClick={() => {
							setNotice("");
							save.reset();
							setDraft(pins.data ?? null);
						}}
					>
						Edit
					</Button>
				)}
			</div>
			{notice && (
				<p role="alert" className="px-3 text-xs text-destructive">
					{notice}
				</p>
			)}
			{(pins.isPending || reloading) && (
				<output aria-label="Loading pinned Sources" className="px-3">
					<Skeleton className="h-10 w-full" />
				</output>
			)}
			{pins.isError && !draft && (
				<div className="flex flex-col gap-2 px-3">
					<p role="alert" className="text-xs text-destructive">
						Could not load pinned Sources.
					</p>
					<Button variant="ghost" size="sm" onClick={() => pins.refetch()}>
						Retry
					</Button>
				</div>
			)}
			{!pins.isPending && !pins.isError && !reloading && !sources.length && (
				<div className="flex flex-col gap-2 px-3 text-xs text-muted-foreground">
					<p>
						{draft
							? "All pins removed in this draft."
							: "No pinned Sources yet."}
					</p>
					{!draft && (
						<Link
							to="/sources"
							onClick={onClose}
							className="underline underline-offset-4"
						>
							Manage Sources
						</Link>
					)}
				</div>
			)}
			<div
				ref={list}
				className="flex min-h-0 flex-col overflow-y-auto"
				onPointerMove={dragMove}
				onPointerUp={stopDrag}
				onPointerCancel={stopDrag}
			>
				{sources.map((source, index) =>
					draft ? (
						<div
							key={source.id}
							data-pin-id={source.id}
							className="flex flex-col gap-1 rounded-lg px-1 py-1 data-[dragging]:bg-secondary"
							data-dragging={dragging === source.id || undefined}
						>
							<div className="flex min-w-0 items-center gap-1">
								<Button
									variant="ghost"
									size="icon"
									className="touch-none cursor-grab"
									aria-label={`Drag ${source.name} to reorder`}
									aria-describedby={helpId}
									disabled={busy}
									onPointerDown={(event) => startDrag(event, source.id)}
									onLostPointerCapture={stopDrag}
								>
									<GripVertical />
								</Button>
								<span className="min-w-0 flex-1 truncate text-xs">
									{source.name}
								</span>
								<Button
									variant="ghost"
									size="icon"
									disabled={busy}
									aria-label={`Unpin ${source.name}`}
									onClick={() =>
										setDraft({
											...draft,
											sources: sources.filter((item) => item.id !== source.id),
										})
									}
								>
									<PinOff />
								</Button>
							</div>
							<div className="flex justify-end gap-1">
								<Button
									variant="ghost"
									size="icon"
									aria-label={`Move ${source.name} up`}
									disabled={busy || index === 0}
									onClick={() => move(source.id, sources[index - 1].id)}
								>
									<ArrowUp />
								</Button>
								<Button
									variant="ghost"
									size="icon"
									aria-label={`Move ${source.name} down`}
									disabled={busy || index === sources.length - 1}
									onClick={() => move(source.id, sources[index + 1].id)}
								>
									<ArrowDown />
								</Button>
							</div>
						</div>
					) : (
						!reloading &&
						!pins.isError && (
							<Link
								key={source.id}
								aria-label={source.name}
								to="/sources/$sourceId"
								params={{ sourceId: source.id }}
								onClick={onClose}
								className={buttonVariants({
									variant:
										path === `/sources/${source.id}` ? "secondary" : "ghost",
									className: collapsed
										? "min-h-10 justify-center px-0"
										: "min-h-10 justify-start px-3 text-xs",
								})}
							>
								<SourceAvatar
									name={source.name}
									imageId={source.profileImageId}
									sourceId={source.id}
									size={24}
								/>
								<span className={collapsed ? "sr-only" : "truncate"}>
									{source.name}
								</span>
							</Link>
						)
					),
				)}
			</div>
			{draft && (
				<>
					<p
						id={helpId}
						className="shrink-0 px-3 text-xs text-muted-foreground"
					>
						Drag to reorder. On touch screens, hold the handle first, or use the
						arrow buttons.
					</p>
					<div className="flex shrink-0 gap-2 px-3">
						<Button size="sm" disabled={busy} onClick={persist}>
							{save.isPending ? "Saving..." : "Save"}
						</Button>
						<Button
							size="sm"
							variant="ghost"
							disabled={busy}
							onClick={() => {
								stopDrag();
								setDraft(null);
								setNotice("");
								save.reset();
							}}
						>
							Cancel
						</Button>
					</div>
				</>
			)}
		</section>
	);
}
