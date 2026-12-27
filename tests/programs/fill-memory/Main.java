import java.util.ArrayList;
import java.util.List;

public class Main {
    public static void main(String[] args) {
        List<byte[]> all = new ArrayList<>();
        while (true) {
            all.add(new byte[10_000_000]);
            System.out.println(all.size() * 10 + " MB");
        }
    }
}
