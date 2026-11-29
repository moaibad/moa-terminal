<script lang="ts">
  // A miniature of the window drawn with one theme's own tokens (the theme
  // CSS also matches .theme-preview[data-theme]), so the picker shows the
  // real shape and colors instead of a swatch. Sizes are scaled down.
  let { id }: { id: string } = $props();
</script>

<div class="theme-preview" data-theme={id} aria-hidden="true">
  <!-- A stand-in desktop: only a see-through theme (Frosted) lets it show. -->
  <div class="wall"></div>
  <div class="win">
    <div class="bar"><i class="dot"></i><i class="dot"></i><i class="dot"></i></div>
    <div class="main">
      <div class="side panel">
        <i class="line w70 strong"></i>
        <i class="line w90"></i>
        <i class="line w60"></i>
        <i class="line w80"></i>
      </div>
      <div class="work panel">
        <div class="tabs">
          <span class="tab on"></span>
          <span class="tab"></span>
        </div>
        <div class="body">
          <i class="line w60 strong"></i>
          <i class="line w90"></i>
          <i class="line w75"></i>
          <div class="input"><i class="send"></i></div>
        </div>
      </div>
    </div>
  </div>
</div>

<style>
  .theme-preview { position: relative; height: 112px; overflow: hidden; border-radius: 8px; color: var(--text); }
  .wall {
    position: absolute; inset: 0;
    background:
      radial-gradient(70% 90% at 15% 20%, #6d7fd6 0%, transparent 70%),
      radial-gradient(60% 80% at 85% 85%, #c27a9b 0%, transparent 70%),
      radial-gradient(50% 60% at 70% 15%, #4aa3a0 0%, transparent 70%),
      #2c3247;
  }
  .win { position: absolute; inset: 0; display: flex; flex-direction: column; background: var(--app-bg); }
  .bar { height: 14px; flex: none; display: flex; align-items: center; gap: 3px; padding: 0 6px; background: var(--titlebar-bg); border-bottom: 1px solid var(--titlebar-border); }
  .dot { width: 4px; height: 4px; border-radius: 50%; background: var(--text-3); opacity: 0.6; }
  .main { flex: 1; display: flex; min-height: 0; padding: 0 calc(var(--shell-pad) / 2) calc(var(--shell-pad) / 2); gap: calc(var(--shell-gap) / 2); }
  .panel {
    border-style: solid; border-color: var(--panel-border); border-radius: calc(var(--panel-radius) / 2);
    box-shadow: var(--panel-shadow); overflow: hidden;
  }
  .side { width: 30%; display: flex; flex-direction: column; gap: 5px; padding: 8px 6px; background: var(--side-bg); border-width: var(--side-border-width); }
  .work { flex: 1; display: flex; flex-direction: column; min-width: 0; background: var(--work-bg); border-width: var(--work-border-width); }
  .tabs { height: 14px; flex: none; display: flex; gap: calc(var(--tab-gap) / 2); padding: 0 0 0 3px; background: var(--tabbar-bg); }
  .tab { width: 30px; margin: 2px 0; border-radius: calc(var(--tab-radius) / 2); border-right: var(--tab-sep); }
  .tab.on { background: var(--tab-active-bg); box-shadow: var(--tab-active-shadow); }
  .body { flex: 1; display: flex; flex-direction: column; gap: 5px; padding: 8px 8px 6px; min-height: 0; }
  .line { display: block; height: 4px; border-radius: 2px; background: var(--text-3); opacity: 0.45; }
  .line.strong { background: var(--text); opacity: 0.75; }
  .w60 { width: 60%; } .w70 { width: 70%; } .w75 { width: 75%; } .w80 { width: 80%; } .w90 { width: 90%; }
  .input { margin-top: auto; height: 14px; display: flex; justify-content: flex-end; align-items: center; padding: 0 3px; background: var(--input-bg); border: 1px solid var(--border-strong); border-radius: 5px; }
  .send { width: 8px; height: 8px; border-radius: 3px; background: var(--primary-bg); }
</style>
