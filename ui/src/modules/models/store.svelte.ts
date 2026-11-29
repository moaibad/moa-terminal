import { rpc } from "../../core/rpc";
import type { ModelsReply } from "../../core/types";
import { canonical, effortForModel } from "./efforts";

/** The model/effort/permission mode picked for a profile; "" means the
 *  default. `permission` is optional so a pick of only a model keeps it. */
export interface Choice { model: string; effort: string; permission?: string }

interface ListState {
  models: ModelsReply["models"]; efforts: string[]; resumeKeepsModel: boolean; switchesInPlace: boolean; perModelEfforts: boolean;
  loading: boolean; error: string;
}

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
  models.lists[profileId] = {
    models: cur?.models ?? [], efforts: cur?.efforts ?? [], resumeKeepsModel: cur?.resumeKeepsModel ?? false, switchesInPlace: cur?.switchesInPlace ?? false,
    perModelEfforts: cur?.perModelEfforts ?? false, loading: true, error: "",
  };
  rpc
    .call<ModelsReply>("models.list", { profileId })
    .then((r) => {
      models.lists[profileId] = {
        models: r.models ?? [], efforts: r.efforts ?? [], resumeKeepsModel: !!r.resumeKeepsModel, switchesInPlace: !!r.switchesInPlace,
        perModelEfforts: !!r.perModelEfforts, loading: false, error: "",
      };
      fixRemembered(profileId);
    })
    .catch((e) => {
      models.lists[profileId] = {
        models: [], efforts: [], resumeKeepsModel: false, switchesInPlace: false, perModelEfforts: false, loading: false,
        error: e instanceof Error ? e.message : String(e),
      };
    });
}

// A pick remembered before efforts were per model may pair a model with an
// effort it doesn't take, which the daemon refuses: New would then fail with
// no tab left to change the pick from.
function fixRemembered(profileId: string) {
  const c = models.choices[profileId];
  const list = models.lists[profileId];
  if (!c || !list) return;
  const cur = canonical(list, c.model, c.effort);
  const effort = effortForModel(list, cur.model, cur.effort);
  if (cur.model !== c.model || effort !== c.effort) remember(profileId, { ...c, model: cur.model, effort });
}

/** The model's name ("Opus"), the agent's own name for it when it reported
 *  one. The effort has a chip of its own. */
export function modelLabel(profileId: string, model: string, reported = ""): string {
  const list = models.lists[profileId];
  const id = canonical(list, model, "").model;
  return reported || list?.models.find((m) => m.id === id)?.name || model || "Default model";
}
