class CheckDigit {
    /** Calculates the last digit from the others. */
    static char of(String digits) {
        int sum = 0;
        for (int i = 0; i < digits.length(); i++) {
            // From the right, every other digit is doubled.
            int last = digits.length() - 1;
            int digit = digits.charAt(last - i) - '0';
            if (i % 2 == 0) {
                digit *= 2;
                if (digit > 9) digit -= 9;
            }
            sum += digit;
        }
        return (char) ('0' + (10 - sum % 10) % 10);
    }
}
