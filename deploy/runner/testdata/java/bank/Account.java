package bank;

public record Account(int balance) {
    public int deposit(int amount) {
        return balance + amount;
    }
}
