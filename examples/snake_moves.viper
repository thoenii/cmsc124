// Snake position changes with each key press.
// dx and dy exist only inside their block; headX and headY are global.

let headX = 5;
let headY = 5;

print("Start");
print("x:");
print(headX);
print("y:");
print(headY);

// key: up (y shrinks, because row 0 is the top of the board)
{
  let dx = 0;
  let dy = -1;
  headX = headX + dx;
  headY = headY + dy;
}
print("After up");
print("x:");
print(headX);
print("y:");
print(headY);

// key: right
{
  let dx = 1;
  let dy = 0;
  headX = headX + dx;
  headY = headY + dy;
}
print("After right");
print("x:");
print(headX);
print("y:");
print(headY);

// key: down (y grows)
{
  let dx = 0;
  let dy = 1;
  headX = headX + dx;
  headY = headY + dy;
}
print("After down");
print("x:");
print(headX);
print("y:");
print(headY);

// key: left
{
  let dx = -1;
  let dy = 0;
  headX = headX + dx;
  headY = headY + dy;
}
print("After left");
print("x:");
print(headX);
print("y:");
print(headY);