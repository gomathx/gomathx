package gomathx

import "testing"

func TestAdd(t *testing.T) {
	if Add(10, 20) != 30 {
		t.Error("Add failed")
	}
}

func TestSubtract(t *testing.T) {
	if Subtract(20, 10) != 10 {
		t.Error("Subtract failed")
	}
}

func TestMultiply(t *testing.T) {
	if Multiply(5, 6) != 30 {
		t.Error("Multiply failed")
	}
}

func TestDivide(t *testing.T) {
	result, err := Divide(20, 4)

	if err != nil || result != 5 {
		t.Error("Divide failed")
	}

	_, err = Divide(10, 0)

	if err == nil {
		t.Error("Expected division by zero error")
	}
}

func TestSquare(t *testing.T) {
	if Square(5) != 25 {
		t.Error("Square failed")
	}
}

func TestIsPrime(t *testing.T) {
	if !IsPrime(17) {
		t.Error("17 should be prime")
	}

	if IsPrime(20) {
		t.Error("20 should not be prime")
	}

	if IsPrime(1) {
		t.Error("1 should not be prime")
	}
}

func TestMax(t *testing.T) {
	if Max(10, 20) != 20 {
		t.Error("Max failed")
	}
}

func TestMin(t *testing.T) {
	if Min(10, 20) != 10 {
		t.Error("Min failed")
	}
}

func TestCube(t *testing.T) {
	if Cube(5) != 125 {
		t.Error("Cube failed")
	}
}

func TestIsEven(t *testing.T) {
	if !IsEven(10) || IsEven(7) {
		t.Error("IsEven failed")
	}
}

func TestIsOdd(t *testing.T) {
	if !IsOdd(7) || IsOdd(10) {
		t.Error("IsOdd failed")
	}
}

func TestAverage(t *testing.T) {
	if Average(10, 20) != 15 {
		t.Error("Average failed")
	}
}
