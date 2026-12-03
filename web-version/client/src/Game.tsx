import "./Game.css"

function Game() {

  return (
    <>
    <div className="body">
      <header>
        <h1>Tic, Tac, GO!</h1>
      </header>

      <div className="players">
        <div className="player-card">
          <h3>Player One</h3>
          <p>X</p>
        </div>
        <div className="player-card">
          <h3>Player Two</h3>
          <p>O</p>
        </div>
      </div>
      <div className="divider"></div>

      <div className="grid-area">
        <div className="grid-row">
          <div className="box"></div>
          <div className="box"></div>
          <div className="box"></div>
        </div>
        <div className="grid-row">
          <div className="box"></div>
          <div className="box"></div>
          <div className="box"></div>
        </div>
        <div className="grid-row">
          <div className="box"></div>
          <div className="box"></div>
          <div className="box"></div>
        </div>
      </div>

      <div className="legend">
        <div className="legend-item">
          <div
            className="legend-swatch"
            // style="background: var(--player-one)"
          ></div>
          Player One
        </div>
        <div className="legend-item">
          <div
            className="legend-swatch"
            //  style="background: var(--player-two)"
          ></div>
          Player Two
        </div>
      </div>
    </div>
    </>
  )
}

export default Game
