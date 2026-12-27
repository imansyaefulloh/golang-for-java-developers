import java.util.ArrayList;
import java.util.List;

public class Main {
    public static void main(String[] args) {
        List<byte[]> all = new ArrayList<>();
        for (int i = 0; i < 20; i++) {
            byte[] block = new byte[10_000_000];
            java.util.Arrays.fill(block, (byte) 1);
            all.add(block);
        }
        System.out.println("kept " + all.size() * 10 + " MB");
    }
}
