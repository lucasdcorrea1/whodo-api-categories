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

3. **Gerar relatório HTML padrão (abre no navegador)**
   ```bash
   go tool cover -html=coverage
   ```

4. **Gerar relatório detalhado por função**
   ```bash
   go tool cover -func=coverage
   ```

5. **Gerar relatório HTML bonito e interativo (recomendado)**
   ```bash
   # Instalar gocover
   go install github.com/axw/gocov/gocov@latest
   go install github.com/matm/gocov-html@latest
   
   # Gerar relatório
   gocov test ./... | gocov-html > coverage.html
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
- O relatório do gocov-html oferece uma interface mais moderna e interativa 