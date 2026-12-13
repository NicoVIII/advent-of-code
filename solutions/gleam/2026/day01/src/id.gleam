pub opaque type Id {
  Id(Int)
}

pub fn new(value: Int) -> Result(Id, _) {
  case value <= 0 {
    True -> Error(Nil)
    False -> Ok(Id(value))
  }
}

pub fn value(id: Id) -> Int {
  case id {
    Id(v) -> v
  }
}
