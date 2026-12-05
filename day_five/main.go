package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

const (
	backspace = "bksp"
	octal = "oct"
	replaceOp = "->"
	divide = byte('/')
	multiply = byte('*')
)

type action struct {
	actionType string
	actionFunc func(self *action, other string) string
	left, right string
}

func genActionKey(actions []action) string {
	b := strings.Builder{}
	for _, act := range actions {
		b.WriteString(act.actionType)
		b.WriteString(",")
	}
	return b.String()
}

func initPossibleActions(tokens []string, possibleActions []action) []action {
	for _, token := range tokens {
		if token == backspace {
			possibleActions = append(possibleActions, action{
				actionType: "bck",
				actionFunc: func(self *action, other string) string {
					return string([]rune(other)[:len([]rune(other)) - 1])
				},
			})
			continue
		}
		if strings.Contains(token, replaceOp) {
			before, after, _ := strings.Cut(token, replaceOp)
			possibleActions = append(possibleActions, action{
				actionType: fmt.Sprintf("%srep%s", after, before),
				actionFunc: func(self *action, other string) string {
					r := strings.NewReplacer(self.left, self.right)
					return r.Replace(other)
				},
				left: before,
				right: after,
			})
			continue
		}
		if token[0] == divide {
			_, after, _ := strings.Cut(token, string(divide))
			possibleActions = append(possibleActions, action {
				actionType: fmt.Sprintf("div%s",after),
				actionFunc: func(self *action, other string) string {
					oth, err := strconv.ParseInt(other, 10, 32)
					if err != nil {
						fmt.Println(err.Error())
						os.Exit(1)
					}
					r, err := strconv.ParseInt(self.right, 10, 32)
					if err != nil {
						fmt.Println(err.Error())
						os.Exit(1)
					}
					return strconv.Itoa(int(oth / r))
				},
				right: after,
			})
			continue
		}
		if token[0] == multiply {
			_, after, _ := strings.Cut(token, string(multiply))
			possibleActions = append(possibleActions, action {
				actionType: fmt.Sprintf("mul%s", after),
				actionFunc: func(self *action, other string) string {
					oth, err := strconv.ParseInt(other, 10, 32)
					if err != nil {
						fmt.Println(err.Error())
						os.Exit(1)
					}
					r, err := strconv.ParseInt(self.right, 10, 32)
					if err != nil {
						fmt.Println(err.Error())
						os.Exit(1)
					}
					return strconv.Itoa(int(oth * r))
				},
				right: after,
			})
			continue
		}
		if token == octal {
			possibleActions = append(possibleActions, action {
				actionType: "oct",
				actionFunc: func(self *action, other string) string {
					i, err := strconv.ParseInt(other, 10, 32)
					if err != nil {
						fmt.Println(err.Error())
						os.Exit(1)
					}
					return strconv.FormatInt(i, 8)
				},
			})
			continue
		}
		possibleActions = append(possibleActions, action {
			actionType: fmt.Sprintf("app%s", token),
			actionFunc: func(self *action, other string) string {
				b := strings.Builder{}
				b.WriteString(other)
				b.WriteString(self.left)
				return b.String()
			},
			left: token,
		})
		continue
	}
	return possibleActions
}

func main() {
	file, err := os.ReadFile("input.txt")
	if err != nil {
		fmt.Println(err.Error())
	}

	inputStr := string(file)
	r := strings.NewReplacer("[", "", "]", "", "\r", "", "\n", "", "\r\n", "", "\n\r", "")

	inputStr = r.Replace(inputStr)

	fmt.Println(inputStr)
	tokens := strings.Split(inputStr, " ")
	possibleActions := make([]action, 0, len(tokens))
	//nullAction
	// possibleActions = append(possibleActions, action {
		// actionType: "nullAction",
	// })
	possibleActions = initPossibleActions(tokens, possibleActions)
	sum := int64(0)
	seen := map[int64]bool{}
	// go has no queue by default, but channels are fifo- so, queue.
	type queueItem struct {
		value int64
		// depth int
	}
	queue := make([]queueItem, 0, 4096)
	queue = append(queue, queueItem{
		value: 0,
		// depth: 0,
	})
	for len(queue) > 0 {
		current := queue[len(queue) - 1]
		queue = queue[:len(queue) - 1]
		// if current.depth >= 3 {
			// continue
		// }
		valStr := strconv.Itoa(int(current.value))
		for _, act := range possibleActions {
			newValStr := act.actionFunc(&act,valStr)
			if newValStr == "" || len(newValStr) > 4 {
				continue
			}
			val, err := strconv.ParseInt(newValStr, 10, 32)
			if err != nil {
				fmt.Println(err.Error())
				return
			}
			if seen[val] {
				continue
			} else {
				seen[val] = true
				sum += val 
				queue = append(queue, queueItem {
					value: val,
					// depth: current.depth + 1,
				})
			}
		}
	}

	fmt.Println(sum)
}
