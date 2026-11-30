if (1 < 2 and 2 < 3) {
  print("both"); // expect: both
}

if (false or false) {
  print("no");
} else {
  print("neither"); // expect: neither
}

let i = 0;
while (i < 5 and i != 2) {
  print(i); // expect: 0
           // expect: 1
  i = i + 1;
}