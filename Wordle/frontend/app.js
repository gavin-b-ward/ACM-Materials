const MAX_ROWS = 5;
const MAX_COLS = 5;

const grid = document.getElementById("grid");
const message = document.getElementById("message");
const submitBtn = document.getElementById("submit-btn");
const resetBtn = document.getElementById("reset-btn");
const correctCount = document.getElementById("correct-count");
const presentCount = document.getElementById("present-count");
const absentCount = document.getElementById("absent-count");

let gameId = null;
let currentRow = 0;
let currentCol = 0;
let gameOver = false;
let isSubmitting = false;
const letters = Array.from({ length: MAX_ROWS }, () => Array(MAX_COLS).fill(""));
const statuses = Array.from({ length: MAX_ROWS }, () => Array(MAX_COLS).fill(""));

const tiles = [];

const buildGrid = () => {
  grid.innerHTML = "";
  tiles.length = 0;
  for (let row = 0; row < MAX_ROWS; row += 1) {
    for (let col = 0; col < MAX_COLS; col += 1) {
      const tile = document.createElement("div");
      tile.className = "tile";
      tile.setAttribute("role", "gridcell");
      tile.dataset.row = row;
      tile.dataset.col = col;
      grid.appendChild(tile);
      tiles.push(tile);
    }
  }
};

const setMessage = (text) => {
  message.textContent = text;
};

const updateCounts = (counts) => {
  correctCount.textContent = counts.correct;
  presentCount.textContent = counts.present;
  absentCount.textContent = counts.absent;
};

const refreshGrid = () => {
  tiles.forEach((tile) => {
    const row = Number(tile.dataset.row);
    const col = Number(tile.dataset.col);
    tile.textContent = letters[row][col];
    tile.className = "tile";
    if (row === currentRow && col === currentCol) {
      tile.classList.add("active");
    }
    if (statuses[row][col]) {
      tile.classList.add(statuses[row][col]);
    }
  });
};

const applyReveal = (row) => {
  tiles.forEach((tile) => {
    if (Number(tile.dataset.row) === row) {
      tile.classList.add("reveal");
    }
  });
};

const setBusy = (busy) => {
  isSubmitting = busy;
  submitBtn.disabled = busy || gameOver;
  resetBtn.disabled = busy;
};

const createGame = async () => {
  setBusy(true);
  setMessage("Creating new game...");
  const response = await fetch("/game", { method: "POST" });
  if (!response.ok) {
    throw new Error("Failed to create game.");
  }
  const data = await response.json();
  gameId = Number(data?.id);
  if (!Number.isInteger(gameId)) {
    throw new Error("Invalid game id returned.");
  }
  setMessage("Game ready. Make your first guess.");
  setBusy(false);
};

const deleteGame = async () => {
  if (gameId === null) {
    return;
  }
  await fetch(`/game/${gameId}`, { method: "DELETE" });
  gameId = null;
};

const sendGuess = async (guess) => {
  if (gameId === null) {
    throw new Error("No game is active.");
  }
  const response = await fetch(`/game/${gameId}/guess`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ word: guess.toLowerCase() }),
  });
  if (!response.ok) {
    throw new Error("Guess failed.");
  }
  const data = await response.json();
  if (!Array.isArray(data?.guess_status) || data.guess_status.length !== MAX_COLS) {
    throw new Error("Invalid guess response.");
  }
  if (!data?.game_state) {
    throw new Error("Missing game state response.");
  }
  return data;
};

const submitGuess = async () => {
  if (gameOver || isSubmitting) {
    return;
  }

  if (currentCol < MAX_COLS) {
    setMessage("Enter 5 letters before submitting.");
    return;
  }

  setBusy(true);
  try {
    const guess = letters[currentRow].join("");
    const result = await sendGuess(guess);
    const counts = { correct: 0, present: 0, absent: 0 };

    for (let i = 0; i < MAX_COLS; i += 1) {
      const status = result.guess_status[i];
      if (!["correct", "present", "absent"].includes(status)) {
        throw new Error("Unexpected status in response.");
      }
      statuses[currentRow][i] = status;
      counts[status] += 1;
    }

    updateCounts(counts);
    applyReveal(currentRow);
    refreshGrid();

    if (result.game_state === "won") {
      setMessage("You win! Great job.");
      gameOver = true;
      submitBtn.disabled = true;
      setBusy(false);
      return;
    }

    if (result.game_state === "lost") {
      setMessage("Game over. Start a new game to try again.");
      gameOver = true;
      submitBtn.disabled = true;
      setBusy(false);
      return;
    }

    currentRow += 1;
    currentCol = 0;
    setMessage("");
    refreshGrid();
    setBusy(false);
  } catch (error) {
    setMessage(error.message || "Something went wrong.");
    setBusy(false);
  }
};

const handleKey = (event) => {
  if (gameOver) {
    return;
  }

  const key = event.key;

  if (key === "Enter") {
    submitGuess();
    return;
  }

  if (key === "Backspace") {
    if (currentCol > 0) {
      currentCol -= 1;
      letters[currentRow][currentCol] = "";
      refreshGrid();
    }
    return;
  }

  if (/^[a-zA-Z]$/.test(key)) {
    if (currentCol < MAX_COLS) {
      letters[currentRow][currentCol] = key.toUpperCase();
      currentCol += 1;
      refreshGrid();
    }
  }
};

const resetGame = async () => {
  if (isSubmitting) {
    return;
  }
  setBusy(true);
  currentRow = 0;
  currentCol = 0;
  gameOver = false;
  for (let row = 0; row < MAX_ROWS; row += 1) {
    for (let col = 0; col < MAX_COLS; col += 1) {
      letters[row][col] = "";
      statuses[row][col] = "";
    }
  }
  updateCounts({ correct: 0, present: 0, absent: 0 });
  setMessage("");
  submitBtn.disabled = false;
  refreshGrid();
  try {
    await deleteGame();
    await createGame();
  } catch (error) {
    setMessage(error.message || "Unable to restart game.");
    setBusy(false);
  }
};

submitBtn.addEventListener("click", submitGuess);
resetBtn.addEventListener("click", resetGame);
document.addEventListener("keydown", handleKey);

buildGrid();
refreshGrid();
createGame().catch((error) => {
  setMessage(error.message || "Unable to start game.");
  setBusy(false);
});
