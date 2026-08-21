# repo-vacuum 🧹

> Limpador inteligente e concorrente de artefatos de desenvolvimento e caches órfãos em Go (Bubbletea + Lipgloss).

`repo-vacuum` varre seus diretórios de projetos para identificar e recuperar gigabytes de espaço em disco consumidos por `node_modules`, `target/` (Cargo/Maven), ambientes virtuais `.venv/`, caches de build (`dist`, `.next`, `.turbo`, `.gradle`) e caches Python (`__pycache__`, `.pytest_cache`).

---

## ⚡ Recursos Principais

- 🚀 **Scan Concorrente de Alta Performance:** Worker pool em Go que analisa milhares de diretórios em subsegundos.
- 🛡️ **Deleção Segura & Validação de Caminho:** Proteção estrita contra deleção acidental de caminhos rasos, raiz ou home.
- 🖥️ **TUI Interativa (Bubbletea):**
  - Navegação fluida com ordenação por tamanho, data ou caminho.
  - Seleção individual (`Espaço`), em lote (`a`) e filtro instantâneo (`/`).
  - Confirmação com sumário detalhado de bytes a liberar.
- 📊 **Modo CLI & Scripting:**
  - Subcomando `scan`: Tabela consolidada no terminal com resumo por categoria.
  - Subcomando `clean`: Deleção direta com suporte a `--dry-run` e filtros (`--older-than 30d`, `--type node_modules,target`).

---

## 🛠️ Instalação e Build

Requisitos: Go 1.22+

```bash
# Compilar binário
make build

# Executar testes unitários com race detector
make test

# Executar a TUI
make run
```

---

## 🚀 Uso

### 1. Abrir TUI Interativa
```bash
./bin/repo-vacuum
# ou apontando para um diretório específico:
./bin/repo-vacuum ~/Documents/projects
```

### 2. Apenas Escanear e Exibir Tabela
```bash
./bin/repo-vacuum scan ~/projects
```

### 3. Limpeza Automatizada com Dry-Run
```bash
# Simular limpeza de pastas com mais de 30 dias sem modificação
./bin/repo-vacuum clean ~/projects --older-than 30d --dry-run

# Limpar apenas node_modules e target
./bin/repo-vacuum clean ~/projects --type node_modules,target
```

---

## ⌨️ Atalhos da TUI

| Tecla | Ação |
|---|---|
| `↑` / `k`, `↓` / `j` | Navegar pela lista |
| `Espaço` | Marcar / Desmarcar item |
| `a` | Selecionar / Desmarcar todos |
| `s` | Alternar ordenação (Tamanho / Data / Caminho) |
| `/` | Ativar filtro de texto |
| `d` | Deletar selecionados (abre confirmação) |
| `r` | Re-escanear diretórios |
| `q` / `Ctrl+C` | Sair |
