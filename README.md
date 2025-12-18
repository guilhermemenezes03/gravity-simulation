# Ginnungagap - Simulação N-Body de Gravidade

Uma simulação 2D de gravidade N-corpos inspirada na mitologia nórdica, implementada em Go usando Raylib. Demonstra as leis de Newton, Kepler e conservação de energia/momento.

## Funcionalidades

- **Física Newtoniana Completa:** Gravidade O(n²), integração Velocity Verlet para conservação de energia, colisões elásticas.
- **Previsão de Colisões:** Simulação forward para alertar sobre colisões iminentes.
- **Controles Interativos:** Ajuste massas e raios em tempo real para testar teorias.
- **Visualização:** Rastros orbitais, FPS, alertas visuais.
- **Compatibilidade:** Cross-platform (Windows, Linux, macOS).

## Instalação

### Dependências
- Go 1.19+ (latest stable recommended)
- Raylib (biblioteca gráfica)

### Passos
1. Clone ou baixe o repositório.
2. Instale dependências:
   ```bash
   go mod init gravity
   go get github.com/gen2brain/raylib-go/raylib
   ```
3. **Windows:** Baixe `raylib.dll` (x64) de [Raylib Releases](https://github.com/raysan5/raylib/releases) e coloque na pasta do projeto.
4. Compile:
   ```bash
   go build .
   ```
5. Execute:
   ```bash
   ./gravity  # ou gravity.exe no Windows
   ```

## Controles

- **ESPAÇO:** Pausar/Retomar simulação.
- **1-5:** Selecionar corpo (1=Sol, 2-5=Planetas).
- **Setas Cima/Baixo:** Ajustar massa do corpo selecionado.
- **Setas Esquerda/Direita:** Ajustar raio visual.
- **R:** Resetar órbita circular baseada na massa atual.

## Física Implementada

- **Gravitação Universal:** F = G * m1*m2 / r² (G = 120.0).
- **Integração:** Velocity Verlet (conserva energia).
- **Colisões:** Elásticas, conservando momento linear e energia cinética.
- **Previsão:** Simula 100 passos à frente para detectar colisões futuras.

## Estrutura do Código

- `Aesir`: Struct para corpos (posição, velocidade, aceleração, massa, raio, cor).
- Funções nomeadas em mitologia nórdica (pt-br).
- Loop principal: Atualização física, renderização, controles.

## Testando Teorias

- Ajuste massas para ver efeitos em órbitas (lei de Kepler).
- Observe conservação de energia em colisões.
- Use alertas para evitar colisões caóticas.

## Licença

MIT License - Sinta-se à vontade para usar e modificar.

## Contribuições

Issues e PRs bem-vindos. Mantenha nomes nórdicos!