// Which efforts a model takes, for the effort chip and for keeping an
// effort valid when the model changes. Plain logic, no UI state.
import type { ModelOption } from "../../core/types";

/** The part of a model list these rules need. */
export interface EffortList { models: ModelOption[]; efforts: string[]; perModelEfforts: boolean }

const ORDER = ["low", "medium", "high", "xhigh", "max"];

/** The option a picked model id stands for. An older pick may name one of
 *  a model's variants ("gemini-3.8-flash-low"), which is now the model
 *  "gemini-3.8-flash" with effort "low". */
export function canonical(list: EffortList | undefined, model: string, effort: string): { model: string; effort: string } {
  if (!list?.perModelEfforts || !model || list.models.some((m) => m.id === model)) return { model, effort };
  for (const m of list.models) {
    const level = (m.efforts ?? []).find((e) => `${m.id}-${e}` === model);
    if (level) return { model: m.id, effort: effort || level };
  }
  return { model, effort };
}

/** The efforts a model takes ("" = the agent's default model). */
export function effortsFor(list: EffortList | undefined, model: string): string[] {
  if (!list) return [];
  if (!list.perModelEfforts || !model) return list.efforts;
  return list.models.find((m) => m.id === model)?.efforts ?? [];
}

/** Whether "Default" is an effort choice: the agent then picks its own. A
 *  per-model list without shared efforts (agy) always launches one of the
 *  model's levels, so it has none. */
export function hasDefaultEffort(list: EffortList | undefined): boolean {
  return !list?.perModelEfforts || list.efforts.length > 0;
}

/** The effort to launch a newly picked model with: the current one when it
 *  takes it, else the agent's default when there is one, else the level
 *  nearest the current one (high when none was set). */
export function effortForModel(list: EffortList | undefined, model: string, effort: string): string {
  const levels = effortsFor(list, model);
  if (!levels.length) return "";
  if (effort && levels.includes(effort)) return effort;
  if (hasDefaultEffort(list)) return "";
  const want = ORDER.indexOf(effort || "high");
  let best = levels[0];
  for (const l of levels) {
    const d = Math.abs(ORDER.indexOf(l) - want);
    if (d < Math.abs(ORDER.indexOf(best) - want)) best = l;
  }
  return best;
}

/** "High effort", "XHigh effort", "Default effort". */
export function effortLabel(effort: string): string {
  if (!effort) return "Default effort";
  const name = effort === "xhigh" ? "XHigh" : effort.charAt(0).toUpperCase() + effort.slice(1);
  return `${name} effort`;
}
