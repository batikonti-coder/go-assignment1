1. Map vs slice
- I have type book there used string and bool also Bankaccount used string float64 []string
- Borrow Book used id and if to find the book , map faster because ID find without цикл
- Slice save the steps of history , append to the end 
- steps of go to map is random , books for slice would be read all the steps.

2. Pointer receiver
- func (a *BankAccount) Deposit(amount float64) error  and func (a BankAccount) Deposit(amount float64) error with the * but if dont have it we will have 0 instead of for example 1000 so it`s about address

3. Interface в Company
- employees map[uint64]Employee there we have ID and interface , we can add other types FullTimeEmployee and PartTimeEmployee

4. Change request
- NO, It changes in a random . AddBook and ListAvailableBook would be changed

5. Checkpoint
- Self-check I so some problems in a start and with the connections.