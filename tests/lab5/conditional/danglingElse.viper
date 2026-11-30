let first = true;
let second = false;
if (first)
  if (second)
    print("both");
  else
    print("inner else"); // expect: inner else
print("end");            // expect: end