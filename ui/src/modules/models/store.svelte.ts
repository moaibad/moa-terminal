import { rpc } from "../../core/rpc";
import type { ModelsReply } from "../../core/types";

/** The model/effort/permission mode picked for a profile; "" means the
 *  default. `permission` is optional so a pick of only a model keeps it. */
export interface Choice { model: string; effort: string; permission?: string }

interface ListState { models: ModelsReply["models"]; efforts: string[]; resumeKeepsModel: boolean; loading: boolean; error: string }

// Choices are remembered per profile, so New starts with the last pick.
const KEY = "moa.modelChoice";
export const models = $state({
  choices: load(),
  lists: {} as Record<string, ListState>,
});

function load(): Record<string, Choice> {
  try {
    return JSON.parse(localStorage.getItem(KEY) ?? "{}");
  } catch {
    return {};
  }
}

export function choiceFor(profileId: string): Required<Choice> {
  const c = models.choices[profileId];
  return { model: c?.model ?? "", effort: c?.effort ?? "", permission: c?.permission ?? "" };
}

/** Remembers a pick; what `c` leaves out keeps its remembered value. */
export function remember(profileId: string, c: Partial<Choice>) {
  models.choices[profileId] = { ...choiceFor(profileId), ...c };
  localStorage.setItem(KEY, JSON.stringify(models.choices));
}

/** Loads a profile's model list once (the daemon caches it too). */
export function loadModels(profileId: string, force = false) {
  const cur = models.lists[profileId];
  if (cur && !force && (cur.loading || !cur.error)) return;
  models.lists[profileId] = { models: cur?.models ?? [], efforts: cur?.efforts ?? [], resumeKeepsModel: cur?.resumeKeepsModel ?? false, loading: true, error: "" };
  rpc
    .call<ModelsReply>("models.list", { profileId })
    .then((r) => (models.lists[profileId] = { models: r.models ?? [], efforts: r.efforts ?? [], resumeKeepsModel: !!r.resumeKeepsModel, loading: false, error: "" }))
    .catch((e) => {
      models.lists[profileId] = { models: [], efforts: [], resumeKeepsModel: false, loading: false, error: e instanceof Error ? e.message : String(e) };
    });
}

/** "Opus · high", the agent's own name for its model when it reported one. */
export function modelLabel(profileId: string, model: string, effort: string, reported = ""): string {
  const name = reported || models.lists[profileId]?.models.find((m) => m.id === model)?.name || model || "Default model";
  return effort ? `${name} · ${effort}` : name;
}
