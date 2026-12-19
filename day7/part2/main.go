package main

import (
	"bufio"
	"fmt"
	"io"
	"iter"
	"math/big"
	"os"
	"regexp"
	"slices"
	"strconv"
)

type BigVec struct {
	X *big.Rat
	Y *big.Rat
}

func (u BigVec) Add(v BigVec) {
	u.X.Add(u.X, v.X)
	u.Y.Add(u.Y, v.Y)
}
func (u BigVec) Mul(a *big.Rat) {
	u.X.Mul(u.X, a)
	u.Y.Mul(u.Y, a)
}
func (u BigVec) Clone() BigVec {
	x := (&big.Rat{}).Set(u.X)
	y := (&big.Rat{}).Set(u.Y)
	return BigVec{X: x, Y: y}
}

type Term struct {
	Cof *big.Rat
	Var string
}

// ax + by + ... + K; same side of the equal sign
type LinearEq struct {
	Terms    []Term
	Constant BigVec
}
type SolutionMap map[string]*LinearEq

func (eq *LinearEq) IsConstant() bool { return len(eq.Terms) == 0 }

// remove the term of matching variable from the equation
func (eq *LinearEq) RemoveTerm(variable string) {
	for i := range len(eq.Terms) {
		if eq.Terms[i].Var != variable {
			continue
		}
		// found, replace with last elem and pop end
		eq.Terms[i] = eq.Terms[len(eq.Terms)-1] // also fine if i is last elem, just does nothing this step
		eq.Terms = eq.Terms[:len(eq.Terms)-1]
		return
	}
}

// (x...) += k*(y...)
func (eq *LinearEq) AddMul(y LinearEq, k *big.Rat) {
	for _, otherTerm := range y.Terms {
		found := false
		for i := range len(eq.Terms) {
			if otherTerm.Var == eq.Terms[i].Var {
				found = true

				// multiply the k part before adding, do in a temp var
				// to not overwrite original eq.
				scaled := &big.Rat{}
				scaled.Mul(otherTerm.Cof, k)

				eq.Terms[i].Cof.Add(eq.Terms[i].Cof, scaled)

				if eq.Terms[i].Cof.Sign() != 0 {
					break
				}
				// if coefficient = 0 after the add, delete the term
				eq.Terms[i] = eq.Terms[len(eq.Terms)-1]
				eq.Terms = eq.Terms[:len(eq.Terms)-1]
				break
			}
		}
		if !found {
			cof := new(big.Rat).Set(otherTerm.Cof)
			eq.Terms = append(eq.Terms, Term{
				Cof: cof.Mul(cof, k),
				Var: otherTerm.Var,
			})
		}
	}

	scaled := y.Constant.Clone()
	scaled.Mul(k)
	eq.Constant.Add(scaled)
}

// Substitute solutions into a linear equation. Recursively calls
// itself until the answer is constant or all variables are not yet found
// in the solution map
func (eq *LinearEq) Substitute(m SolutionMap) {
	// copy terms since they will be modified
	var terms = slices.Clone(eq.Terms)

	// substitution phase
	for _, term := range terms {
		sol, ok := m[term.Var]
		if !ok {
			// unsolved
			continue
		}
		// sol is a ptr to the linear equation, before adding it here
		// lets see if it can be solved further

		// should be safe against infinite recursion since:
		// if A = X, save it as m[A] = X
		// but then if later X = A, substitution makes it X = X, since
		// X is not yet in the solution map, and once it enters there
		// it cannot contain A, since A was already in the solution map
		sol.Substitute(m)

		// now substitute in to eq
		eq.RemoveTerm(term.Var)
		eq.AddMul(*sol, term.Cof)
	}
}

// Given a linear equation such that ax + by + ... + k = 0,
// solve for an arbitrary variable (such as x)
// Returns the variable if successful or empty string
func (eq *LinearEq) Solve() string {
	if eq.IsConstant() {
		return ""
	}

	// isolate a term
	solveTerm := eq.Terms[len(eq.Terms)-1]
	eq.Terms = eq.Terms[:len(eq.Terms)-1]

	// now on other side of equal sign, so negate
	solveTerm.Cof.Neg(solveTerm.Cof)
	// solveTerm is now a throwaway, so reuse it to store its reciprocol
	solveTerm.Cof.Inv(solveTerm.Cof)

	// divide everything by coefficient to isolate the variable
	for _, term := range eq.Terms {
		// divide each term
		term.Cof.Mul(term.Cof, solveTerm.Cof)
	}
	eq.Constant.Mul(solveTerm.Cof)

	// done, now x = (by + cz + ... + k) / a
	return solveTerm.Var
}

var regAll = regexp.MustCompile(`^([A-Z]+) is (.+)$`)

var regAt = regexp.MustCompile(`^at ([+-]?\d+),([+-]?\d+)$`)
var regFrom = regexp.MustCompile(`^([+-]?\d+),([+-]?\d+) from ([A-Z]+)$`)
var regBetween = regexp.MustCompile(`^between ([A-Z]+) and ([A-Z]+)$`)

// returns a linear equation = 0
func parseLine(line string) (LinearEq, error) {
	matches := regAll.FindStringSubmatch(line)
	if matches == nil {
		return LinearEq{}, fmt.Errorf("failed to parse line %q", line)
	}

	name, rest := matches[1], matches[2]
	// moving over to other side of '=' causes it to negate
	firstTerm := Term{Var: name, Cof: big.NewRat(-1, 1)}
	if submatches := regAt.FindStringSubmatch(rest); submatches != nil {
		// is at
		return LinearEq{
			Terms:    []Term{firstTerm},
			Constant: parseVec(submatches[1], submatches[2]),
		}, nil
	} else if submatches := regFrom.FindStringSubmatch(rest); submatches != nil {
		// is X,Y from X
		return LinearEq{
			Terms: []Term{
				firstTerm,
				{Var: submatches[3], Cof: big.NewRat(1, 1)},
			},
			Constant: parseVec(submatches[1], submatches[2]),
		}, nil

	} else if submatches := regBetween.FindStringSubmatch(rest); submatches != nil {
		// is between
		return LinearEq{
			Terms: []Term{
				firstTerm,
				{Var: submatches[1], Cof: big.NewRat(1, 2)},
				{Var: submatches[2], Cof: big.NewRat(1, 2)},
			},
			Constant: BigVec{X: big.NewRat(0, 1), Y: big.NewRat(0, 1)},
		}, nil
	}

	return LinearEq{}, fmt.Errorf("failed to parse %q of line %q", rest, line)
}

func parseVec(x, y string) BigVec {
	xInt, err := strconv.Atoi(x)
	if err != nil {
		panic(fmt.Sprintf("%q is not a number", x))
	}

	yInt, err := strconv.Atoi(y)
	if err != nil {
		panic(fmt.Sprintf("%q is not a number", y))
	}

	return BigVec{X: big.NewRat(int64(xInt), 1), Y: big.NewRat(int64(yInt), 1)}
}

func parseInput(r io.Reader) iter.Seq2[LinearEq, error] {
	scanner := bufio.NewScanner(r)
	return func(yield func(LinearEq, error) bool) {
		for scanner.Scan() {
			line := scanner.Text()
			eq, err := parseLine(line)
			if err != nil {
				yield(LinearEq{}, fmt.Errorf("parse error: %w", err))
				return
			}
			if !yield(eq, nil) {
				return
			}
		}
		if err := scanner.Err(); err != nil {
			yield(LinearEq{}, fmt.Errorf("scan error: %w", err))
		}
	}
}

func solve(r io.Reader, w io.Writer, goal string) error {
	solutions := make(SolutionMap)

	for eq, err := range parseInput(r) {
		if err != nil {
			return err
		}

		eq.Substitute(solutions)
		v := eq.Solve()
		solutions[v] = &eq
	}

	sol, ok := solutions[goal]
	if !ok {
		return fmt.Errorf("%q was not in input", goal)
	}
	// with all variables defined, resolve for goal
	sol.Substitute(solutions)
	if !sol.IsConstant() {
		return fmt.Errorf("could not find solution for %q", goal)
	}

	if !(sol.Constant.X.IsInt() && sol.Constant.Y.IsInt()) {
		return fmt.Errorf("solution %v, %v is not an integer", sol.Constant.X, sol.Constant.Y)
	}

	fmt.Fprintf(w, "%d,%d\n", sol.Constant.X.Num(), sol.Constant.Y.Num())
	return nil
}

func main() {
	if err := solve(os.Stdin, os.Stdout, "X"); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
