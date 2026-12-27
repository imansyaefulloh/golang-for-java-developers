import java.util.regex.Pattern;

record Receipt(String customer, int total) {
    /** Only works if the name needs no escaping. */
    String toJson() {
        return """
                {"customer":"%s","total":%d}"""
                .formatted(customer, total);
    }
}

/** Java can't read JSON. Use a library in real programs. */
public class Main {
    static final String INPUT = """
            {"customer": "Rani", "items": [
                {"name": "tea", "price": 4},
                {"name": "rice", "price": 7}
            ]}""";

    static final Pattern CUSTOMER = Pattern.compile(
            "\"customer\": \"(.*?)\"");
    static final Pattern ITEM = Pattern.compile(
            "\"name\": \"(.*?)\", \"price\": (\\d+)");

    public static void main(String[] args) {
        var customer = CUSTOMER.matcher(INPUT);
        if (!customer.find()) {
            System.out.println("Can't read the order");
            return;
        }

        int total = 0;
        var item = ITEM.matcher(INPUT);
        while (item.find()) {
            int price = Integer.parseInt(item.group(2));
            String name = item.group(1);
            System.out.println(name + " costs " + price);
            total += price;
        }

        var receipt = new Receipt(customer.group(1), total);
        System.out.println(receipt.toJson());
    }
}
