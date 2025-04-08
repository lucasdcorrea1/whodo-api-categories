# Whodo API Categories

## Test Coverage

Este documento descreve como gerar e visualizar relatórios de cobertura de testes para o projeto.

### Gerando Relatório de Cobertura

1. **Gerar arquivo de cobertura**
   ```bash
   go test -coverprofile=coverage ./...
   ```

2. **Visualizar cobertura no terminal**
   ```bash
   go test -cover ./...
   ```

3. **Gerar relatório HTML (abre no navegador)**
   ```bash
   go tool cover -html=coverage
   ```

4. **Gerar relatório detalhado por função**
   ```bash
   go tool cover -func=coverage
   ```

### Interpretando os Resultados

- O relatório HTML mostra:
  - Verde: código coberto pelos testes
  - Vermelho: código não coberto pelos testes
  - Cinza: código que não precisa de cobertura (comentários, etc.)

- A cobertura é calculada por:
  - Pacotes
  - Arquivos
  - Funções
  - Linhas de código

### Dicas

- Execute os testes regularmente para manter a cobertura atualizada
- Foque em aumentar a cobertura das áreas críticas do código
- Use o relatório HTML para identificar áreas que precisam de mais testes 