import Cosplay.Accepts

/-! Written by cosplay. A change made here is lost the next time. -/

namespace Cosplay.Written

def «todos.listTodos» : Procedure where
  name := "todos.listTodos"
  way := .load
  input := [("inside", .id "TodoList")]
  gives := .list 0 100 (.field "id" (.id "Todo") <| .field "title" (.text 1 200) <| .field "finished" (.boolean) <| .nofields)
  answers := [.signedOut]
  removes := false
  fails := "Failed to list the to-dos."

def «todos.finishTodo» : Procedure where
  name := "todos.finishTodo"
  way := .act
  input := [("id", .id "Todo"), ("finished", .boolean)]
  gives := .nofields
  answers := [.notFound, .refused, .signedOut]
  removes := false
  fails := "Failed to save the to-do."

def «todos.addTodo» : Procedure where
  name := "todos.addTodo"
  way := .act
  input := [("inside", .id "TodoList"), ("title", .text 1 200)]
  gives := .field "id" (.id "Todo") <| .field "title" (.text 1 200) <| .field "finished" (.boolean) <| .nofields
  answers := [.refused, .signedOut]
  removes := false
  fails := "Failed to add the to-do."

def «todos.deleteTodo» : Procedure where
  name := "todos.deleteTodo"
  way := .act
  input := [("id", .id "Todo")]
  gives := .nofields
  answers := [.notFound, .refused, .signedOut]
  removes := true
  fails := "Failed to delete the to-do."

def program : Program where
  screens := [
    { name := "todos.todos"
      params := [("inside", .id "TodoList")]
      loads := [⟨"todos", ⟨«todos.listTodos», [⟨"inside", []⟩]⟩⟩]
      on := []
      body :=
      .text "To-dos" <|
      .control "New to-do" [] (.open ⟨"todos.writeTodo", [⟨"inside", []⟩]⟩) <|
      .items "todo" ⟨"todos", []⟩ "Nothing to do." (
        .value ⟨"todo", ["finished"]⟩ <|
        .control "Done" [("finished", .boolean)] (.ask ⟨«todos.finishTodo», [⟨"todo", ["id"]⟩, ⟨"finished", []⟩]⟩ none) <|
        .value ⟨"todo", ["title"]⟩ <|
        .control "Delete" [] (.open ⟨"todos.dropTodo", [⟨"todo", []⟩]⟩) <|
        .done) <|
      .done }]
  forms := [
    { name := "todos.writeTodo"
      isQuestion := false
      params := [("inside", .id "TodoList")]
      loads := []
      says := [.inl "New to-do"]
      fields := [("title", .text 1 200)]
      label := "Add"
      ask := ⟨«todos.addTodo», [⟨"inside", []⟩, ⟨"title", []⟩]⟩
      next := none },
    { name := "todos.dropTodo"
      isQuestion := true
      params := [("todo", .field "id" (.id "Todo") <| .field "title" (.text 1 200) <| .field "finished" (.boolean) <| .nofields)]
      loads := []
      says := [.inl "Delete this to-do?"]
      fields := []
      label := "Delete"
      ask := ⟨«todos.deleteTodo», [⟨"todo", ["id"]⟩]⟩
      next := none }]
  menu := []

theorem accepted : program.accepted = true := by decide +kernel

end Cosplay.Written
