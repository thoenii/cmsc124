let x = "a";
{
  let x = "b";
  {
    let x = "c";
    print(x);   // expect: c
  }
  print(x);     // expect: b
}
print(x);       // expect: a