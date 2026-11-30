let x = "outer";
{
  let x = "inner";
  x = "changed";
  print(x);   // expect: changed
}
print(x);     // expect: outer
{
  x = "changed";
}
print(x);     // expect: changed