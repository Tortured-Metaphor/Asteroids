# 🚀 Asteroids - Classic Arcade Game in Go

A faithful recreation of the classic 1979 Atari Asteroids arcade game, built with Go and the Ebiten game engine. Experience the timeless gameplay of navigating through an asteroid field in your spaceship, with vector graphics that stay true to the original aesthetic.

## 🎮 Game Preview

Navigate your triangular spaceship through dangerous asteroid fields, blast rocks into smaller pieces, and survive as long as you can while racking up points!

## ✨ Features

### Core Gameplay
- **Authentic Physics** - Momentum-based movement with realistic inertia and friction
- **360° Rotation** - Smooth ship rotation for precise aiming
- **Thrust Control** - Accelerate in any direction with visual thrust feedback
- **Screen Wrapping** - Seamless edge-to-edge movement for ship, bullets, and asteroids

### Combat System
- **Rapid Fire** - Shoot bullets with spacebar (5 shots per second max)
- **Asteroid Destruction** - Break large asteroids into smaller fragments
- **Progressive Difficulty** - Each wave spawns a fresh field of asteroids
- **Collision Detection** - Precise hit detection between all game objects

### Scoring & Progression
- **Point System**:
  - Large asteroids: 20 points
  - Medium asteroids: 50 points  
  - Small asteroids: 100 points
- **Lives System** - Start with 3 lives
- **Wave Progression** - Clear all asteroids to advance
- **High Score Tracking** - Challenge yourself to beat your best

## 🎯 Controls

| Key | Action |
|-----|--------|
| **←** | Rotate counter-clockwise |
| **→** | Rotate clockwise |
| **↑** | Thrust forward |
| **Space** | Fire bullets |
| **Space** *(Game Over)* | Restart game |

## 🚀 Quick Start

### Prerequisites
- Go 1.19 or higher
- Git

### Installation

1. **Clone the repository**
   ```bash
   git clone https://github.com/Tortured-Metaphor/Asteroids.git
   cd Asteroids
   ```

2. **Install dependencies**
   ```bash
   go mod download
   ```

3. **Run the game**
   ```bash
   go run main.go
   ```

### Building from Source

Create a standalone executable:

```bash
# Build for your current platform
go build -o asteroids

# Run the executable
./asteroids
```

Cross-platform builds:

```bash
# Windows
GOOS=windows GOARCH=amd64 go build -o asteroids.exe

# macOS (Intel)
GOOS=darwin GOARCH=amd64 go build -o asteroids-mac

# macOS (Apple Silicon)
GOOS=darwin GOARCH=arm64 go build -o asteroids-mac-arm

# Linux
GOOS=linux GOARCH=amd64 go build -o asteroids-linux
```

## 🎮 Gameplay Tips

- **Momentum Management** - Your ship maintains velocity in space. Use reverse thrust or rotate to slow down
- **Aim Ahead** - Lead your targets - asteroids keep moving after being hit
- **Use Screen Wrapping** - Exit one side to appear on the other for tactical advantage
- **Clear Small Asteroids** - They're worth the most points but are hardest to hit
- **Stay Mobile** - A moving target is harder to hit. Don't stay still!

## 🛠️ Technical Details

### Architecture
- **Game Engine**: [Ebiten v2](https://ebiten.org/) - A dead simple 2D game library for Go
- **Graphics**: Vector-based rendering for authentic retro aesthetics
- **Physics**: Custom 2D physics with velocity, acceleration, and friction
- **Collision**: Circle-based collision detection for performance

### Project Structure
```
Asteroids/
├── main.go          # Game logic, physics, and rendering
├── go.mod           # Go module definition
├── go.sum           # Dependency checksums
└── README.md        # This file
```

### Key Components
- `Ship` - Player-controlled spacecraft with physics simulation
- `Asteroid` - Procedurally generated space rocks with random vertices
- `Bullet` - Projectiles with limited lifespan
- `Game` - Main game loop, state management, and collision handling

## 🎨 Customization

The game's constants can be easily modified in `main.go`:

```go
const (
    screenWidth  = 800   // Window width
    screenHeight = 600   // Window height
)
```

Adjust gameplay parameters like ship speed, asteroid count, bullet velocity, and more by modifying the respective structs and constants.

## 🤝 Contributing

Contributions are welcome! Feel free to:
- Report bugs
- Suggest new features
- Submit pull requests
- Improve documentation

## 📝 License

This project is open source and available under the MIT License.

## 🙏 Acknowledgments

- Original Asteroids game by Atari (1979)
- [Hajime Hoshi](https://github.com/hajimehoshi) for creating Ebiten
- The Go community for excellent documentation and support

## 🎯 Future Enhancements

Potential features for future versions:
- [ ] Sound effects and background music
- [ ] Power-ups (rapid fire, shield, multi-shot)
- [ ] UFO enemies that shoot back
- [ ] Local high score persistence
- [ ] Multiplayer support
- [ ] Particle effects for explosions
- [ ] Difficulty levels
- [ ] Gamepad support

---

**Enjoy the game!** If you find any bugs or have suggestions, please open an issue on GitHub.

*Built with ❤️ and Go*