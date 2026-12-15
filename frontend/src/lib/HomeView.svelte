<script lang="ts">
  import { bytes } from './format'

  let {
    system,
    disk,
    onscan,
  }: {
    system: any
    disk: any
    onscan: () => void
  } = $props()

  const familyLabel: Record<string, string> = {
    arch: 'Família Arch',
    debian: 'Família Debian/Ubuntu',
    unknown: 'Distribuição não reconhecida',
  }

  const tools = $derived<any[]>(system?.tools ?? [])
  const missingRequired = $derived(tools.filter((t) => !t.found && !t.optional))
</script>

<section class="home">
  <p class="eyebrow">Faxina</p>
  {#if system}
    <h1>{system.name}</h1>
    <ul class="facts">
      <li>{familyLabel[system.family] ?? system.family}</li>
      {#if system.packageManager}<li>Pacotes: <code>{system.packageManager}</code></li>{/if}
      {#if system.filesystem}<li>Disco em <code>{system.filesystem}</code></li>{/if}
      {#if disk}<li>{Math.round(disk.usedPercent)}% cheio, {bytes(disk.freeBytes)} livres</li>{/if}
    </ul>

    {#if system.family === 'unknown'}
      <p class="notice">
        Esta distribuição não é Arch nem Debian/Ubuntu. A pasta pessoal, o Docker e os logs são analisados
        normalmente, mas os pacotes do sistema ficam de fora.
      </p>
    {/if}

    <h2>O que a varredura usa</h2>
    <ul class="tools">
      {#each tools as tool (tool.name)}
        <li class:missing={!tool.found}>
          <span class="state" aria-hidden="true"></span>
          <code class="name">{tool.name}</code>
          <span class="purpose">{tool.purpose}</span>
          <span class="status">
            {#if tool.found}
              encontrado
            {:else if tool.optional}
              ausente, opcional
            {:else}
              ausente
            {/if}
          </span>
          {#if !tool.found && tool.install}
            <code class="install">{tool.install}</code>
          {/if}
        </li>
      {/each}
    </ul>
    {#if missingRequired.length}
      <p class="hint">
        Sem as ferramentas ausentes, os itens que dependem delas simplesmente não aparecem. Nada é limpo sem você revisar.
      </p>
    {/if}
  {:else}
    <h1>Identificando o sistema</h1>
  {/if}

  <button class="primary go" onclick={onscan}>Varrer o disco</button>
</section>

<style>
  .home { display: flex; flex-direction: column; align-items: flex-start; padding-top: 8vh; }
  .eyebrow {
    margin: 0 0 6px;
    color: var(--muted);
    font-size: 0.85rem;
    letter-spacing: 0.08em;
    text-transform: uppercase;
  }
  h1 {
    margin: 0;
    font-family: var(--display);
    font-size: clamp(2.1rem, 4.6vw, 3.4rem);
    font-weight: 650;
    line-height: 1.04;
    letter-spacing: -0.025em;
  }
  .facts {
    display: flex;
    flex-wrap: wrap;
    gap: 6px 18px;
    margin: 12px 0 0;
    padding: 0;
    list-style: none;
    color: var(--muted);
  }
  .facts li + li::before { content: '·'; margin-right: 18px; margin-left: -10px; }
  .notice {
    max-width: 72ch;
    margin: 18px 0 0;
    padding: 9px 12px;
    border-left: 3px solid var(--candidate);
    background: var(--hover);
  }
  h2 {
    margin: 30px 0 8px;
    font-family: var(--display);
    font-size: 1.15rem;
    font-weight: 600;
  }
  .tools {
    width: 100%;
    margin: 0;
    padding: 0;
    list-style: none;
    border-top: 2px solid var(--ink);
  }
  .tools li {
    display: grid;
    grid-template-columns: 12px 110px 1fr auto;
    align-items: baseline;
    gap: 4px 12px;
    padding: 8px 12px;
    border-bottom: 1px solid var(--line);
  }
  .state {
    align-self: center;
    width: 9px;
    height: 9px;
    border-radius: 2px;
    background: var(--removable);
  }
  .missing .state { background: var(--line-strong); }
  .missing .name, .missing .purpose { color: var(--muted); }
  .status { color: var(--muted); font-size: 0.85rem; }
  .install {
    grid-column: 3 / -1;
    justify-self: start;
    padding: 2px 6px;
    border-radius: 3px;
    background: var(--field);
    font-size: 0.82rem;
    user-select: all;
  }
  .hint { margin: 10px 0 0; color: var(--muted); font-size: 0.85rem; }
  .go { margin-top: 26px; padding: 11px 22px; font-size: 1.05rem; }
</style>
