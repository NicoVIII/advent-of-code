pub opaque type Id {
  Id(Int)
}

pub fn new(value: Int) -> Result(Id, Nil) {
  case value <= 0 {
    True -> Error(Nil)
    False -> Ok(Id(value))
  }
}

pub fn to_int(id: Id) -> Int {
  let Id(v) = id
  v
}
