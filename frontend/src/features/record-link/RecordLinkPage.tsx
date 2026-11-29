import { zodResolver } from "@hookform/resolvers/zod";
import { Controller, useForm } from "react-hook-form";
import { z } from "zod";
import { Button } from "#/components/ui/button";
import {
	Field,
	FieldError,
	FieldGroup,
	FieldLabel,
} from "#/components/ui/field";
import { Input } from "#/components/ui/input";
import {
	Select,
	SelectContent,
	SelectGroup,
	SelectItem,
	SelectTrigger,
	SelectValue,
} from "#/components/ui/select";
import { Textarea } from "#/components/ui/textarea";
import { toastManager } from "#/components/ui/toaster";
import { useSaveLink, useSources } from "#/hooks/queries";

const recordLinkSchema = z
	.object({
		sourceId: z.string(),
		body: z.string(),
		title: z.string().trim().min(1, "Please enter an entry title"),
		link: z
			.string()
			.trim()
			.refine(
				(value) => !value || z.url().safeParse(value).success,
				"Please enter a valid link",
			),
		description: z.string().trim(),
		thumbnail: z.union([
			z.literal(""),
			z.url("Please enter a valid image URL"),
		]),
	})
	.refine(
		(value) =>
			!value.sourceId || Boolean(value.link.trim() || value.body.trim()),
		{ path: ["body"], message: "Enter a link or content" },
	);

type RecordLinkForm = z.infer<typeof recordLinkSchema>;

export function RecordLinkPage({ onCreated }: { onCreated?: () => void }) {
	const form = useForm<RecordLinkForm>({
		resolver: zodResolver(recordLinkSchema),
		defaultValues: {
			sourceId: "",
			body: "",
			title: "",
			link: "",
			description: "",
			thumbnail: "",
		},
	});
	const mutation = useSaveLink();
	const sources = useSources();
	const pushSources = (sources.data ?? []).filter(
		(source) => source.type === "push" && source.active,
	);
	const sourceId = form.watch("sourceId");
	const submit = (values: RecordLinkForm) => {
		const { thumbnail, sourceId, body, ...required } = values;
		mutation.mutate(
			{
				...required,
				...(sourceId ? { sourceId } : {}),
				body,
				publishedAt: new Date().toISOString(),
				...(thumbnail ? { thumbnail } : {}),
			},
			{
				onSuccess: ({ created }) => {
					toastManager.add({
						title: created
							? sourceId
								? "Entry added"
								: "Link saved"
							: "Link already exists",
						type: "success",
					});
					if (!created) return;
					form.reset({
						...form.getValues(),
						title: "",
						link: "",
						description: "",
						thumbnail: "",
						body: "",
					});
					onCreated?.();
				},
				onError: (error) => {
					toastManager.add({
						title: "Could not save link",
						description: error.message,
						type: "error",
					});
				},
			},
		);
	};

	return (
		<section>
			<h1 className="sr-only">Add Entry</h1>
			<p className="sr-only">
				Choose a source for your entry. Saved links is the default.
			</p>
			<form className="mt-2" onSubmit={form.handleSubmit(submit)} noValidate>
				<FieldGroup>
					<Field>
						<FieldLabel htmlFor="entry-source">Source</FieldLabel>
						<Select
							value={sourceId || "manual"}
							onValueChange={(value) =>
								form.setValue(
									"sourceId",
									value === "manual" || !value ? "" : value,
									{ shouldValidate: true },
								)
							}
						>
							<SelectTrigger id="entry-source" className="w-full">
								<SelectValue>
									{sourceId
										? pushSources.find((source) => source.id === sourceId)?.name
										: "Saved links"}
								</SelectValue>
							</SelectTrigger>
							<SelectContent>
								<SelectGroup>
									<SelectItem value="manual">Saved links</SelectItem>
									{pushSources.map((source) => (
										<SelectItem key={source.id} value={source.id}>
											{source.name}
										</SelectItem>
									))}
								</SelectGroup>
							</SelectContent>
						</Select>
						{sources.isError && (
							<p className="text-sm text-destructive">
								Could not load Push Sources.
							</p>
						)}
					</Field>
					<Controller
						name="title"
						control={form.control}
						render={({ field, fieldState }) => (
							<Field data-invalid={fieldState.invalid}>
								<FieldLabel htmlFor="entry-title">Entry title</FieldLabel>
								<Input
									{...field}
									id="entry-title"
									aria-invalid={fieldState.invalid}
									aria-describedby={
										fieldState.invalid ? "entry-title-error" : undefined
									}
								/>
								{fieldState.invalid && (
									<FieldError
										id="entry-title-error"
										errors={[fieldState.error]}
									/>
								)}
							</Field>
						)}
					/>
					<Controller
						name="link"
						control={form.control}
						render={({ field, fieldState }) => (
							<Field data-invalid={fieldState.invalid}>
								<FieldLabel htmlFor="entry-link">Link (optional)</FieldLabel>
								<Input
									{...field}
									id="entry-link"
									type="url"
									aria-invalid={fieldState.invalid}
									aria-describedby={
										fieldState.invalid ? "entry-link-error" : undefined
									}
								/>
								{fieldState.invalid && (
									<FieldError
										id="entry-link-error"
										errors={[fieldState.error]}
									/>
								)}
							</Field>
						)}
					/>
					<Controller
						name="description"
						control={form.control}
						render={({ field, fieldState }) => (
							<Field data-invalid={fieldState.invalid}>
								<FieldLabel htmlFor="entry-description">Description</FieldLabel>
								<Input
									{...field}
									id="entry-description"
									aria-invalid={fieldState.invalid}
									aria-describedby={
										fieldState.invalid ? "entry-description-error" : undefined
									}
								/>
								{fieldState.invalid && (
									<FieldError
										id="entry-description-error"
										errors={[fieldState.error]}
									/>
								)}
							</Field>
						)}
					/>
					<Controller
						name="body"
						control={form.control}
						render={({ field, fieldState }) => (
							<Field data-invalid={fieldState.invalid}>
								<FieldLabel htmlFor="entry-body">Content (Markdown)</FieldLabel>
								<Textarea
									{...field}
									id="entry-body"
									aria-invalid={fieldState.invalid}
									aria-describedby={
										fieldState.invalid ? "entry-body-error" : undefined
									}
									rows={6}
								/>
								{fieldState.invalid && (
									<FieldError
										id="entry-body-error"
										errors={[fieldState.error]}
									/>
								)}
							</Field>
						)}
					/>
					<Controller
						name="thumbnail"
						control={form.control}
						render={({ field, fieldState }) => (
							<Field data-invalid={fieldState.invalid}>
								<FieldLabel htmlFor="entry-thumbnail">
									Image URL (optional)
								</FieldLabel>
								<Input
									{...field}
									id="entry-thumbnail"
									type="url"
									aria-invalid={fieldState.invalid}
									aria-describedby={
										fieldState.invalid ? "entry-thumbnail-error" : undefined
									}
								/>
								{fieldState.invalid && (
									<FieldError
										id="entry-thumbnail-error"
										errors={[fieldState.error]}
									/>
								)}
							</Field>
						)}
					/>
					{mutation.isError && (
						<p role="alert" className="text-sm text-destructive">
							Could not save link: {mutation.error.message}
						</p>
					)}
					<Button type="submit" disabled={mutation.isPending}>
						{mutation.isPending
							? "Saving..."
							: sourceId
								? "Add Entry"
								: "Save Link"}
					</Button>
				</FieldGroup>
			</form>
		</section>
	);
}
