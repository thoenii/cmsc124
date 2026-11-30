let a = true;
let b = false;
if (a) {
  if (b) { print("ab"); }
  else { print("a only"); } // expect: a only
}