package utils

const validGoFile = `package testpackage

import (
  "fmt"
	"os"
)

const TestUnusedConst = "TestUnusedConst"
var TestUnusedVar = "TestUnusedVar"

type TestInterface interface {
  TestFunc()
}

type TestStruct struct {
  TestField string
}

func(ts *TestStruct) TestMethod() string {
  return "test_string"
}

func main() {
  fmt.Println("Temporary Test File")
}
	`
const invalidGoFile = `package testpackage

import "fmt"

const TestUnusedConst = "TestUnusedConst"
var TestUnusedVar = "TestUnusedVar"

typo TestInterface interface {
  TestFunc()
}

type TestStruct struct {
  TestField string
}

func main() {
  invalidDecl = "invalid variable declaration"
  fmt.Println("Temporary Test File")
}
	`

const validPyFile = `
import time
from datetime import datetime

CONST_VAR = "CONST_VAR"  # some comment

class TestClass:
    def method(self, *args, **kwargs):
        pass

def main(name: str):
    print(f"Hello, {name}!")
`
const invalidPyFile = `
import "fmt"  # unknown module to import

const TestUnusedConst = "TestUnusedConst" # invalid 'const'

classs TestClass:  # typos in class declaration
		def method(self, *args, **kwargs):
		    pass

def main(name: str)
  print(f"Hello, {name}!")
`
