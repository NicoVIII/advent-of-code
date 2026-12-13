import gleam/int
import gleam/order.{type Order}

pub type Waypoint {
  Red
  Orange
  Yellow
  Green
  Blue
  Violet
}

pub fn from_string(input: String) -> Result(Waypoint, _) {
  case input {
    "r" -> Ok(Red)
    "o" -> Ok(Orange)
    "y" -> Ok(Yellow)
    "g" -> Ok(Green)
    "b" -> Ok(Blue)
    "v" -> Ok(Violet)
    _ -> Error(Nil)
  }
}

fn value(waypoint: Waypoint) -> Int {
  case waypoint {
    Red -> 0
    Orange -> 1
    Yellow -> 2
    Green -> 3
    Blue -> 4
    Violet -> 5
  }
}

pub fn distance_to_next(current: Waypoint, next next: Waypoint) -> Int {
  case current == next {
    True -> 6
    False -> {
      { value(next) - value(current) + 6 } % 6
    }
  }
}

pub fn compare(a: Waypoint, b: Waypoint) -> Order {
  int.compare(value(a), value(b))
}
