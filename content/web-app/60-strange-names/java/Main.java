import java.io.IOException;
import java.nio.file.Files;
import java.nio.file.Path;
import java.util.List;

public class Main {
    // readCareless trusts the name.
    static String readCareless(Path folder, String name)
            throws IOException {
        return Files.readString(folder.resolve(name));
    }

    // readSafe looks where the path really leads.
    static String readSafe(Path folder, String name)
            throws IOException {
        var path = folder.resolve(name).toRealPath();
        if (!path.startsWith(folder.toRealPath())) {
            throw new IOException("outside of the folder");
        }
        return Files.readString(path);
    }

    interface Reader {
        String read(Path folder, String name)
                throws IOException;
    }

    static void show(String way, Reader reader,
            Path folder, String name) {
        try {
            var content = reader.read(folder, name);
            System.out.println("  " + way + " " + content);
        } catch (IOException e) {
            System.out.println("  " + way + " refused");
        }
    }

    public static void main(String[] args)
            throws IOException {
        var dir = Files.createTempDirectory("pigura");
        var pub = dir.resolve("public");
        Files.createDirectory(pub);
        var cat = pub.resolve("cat.txt");
        var diary = dir.resolve("diary.txt");
        var link = pub.resolve("link.txt");
        try {
            Files.writeString(cat, "a cat");
            Files.writeString(diary, "my diary");
            Files.createSymbolicLink(link,
                    Path.of("../diary.txt"));

            for (var name : List.of(
                    "cat.txt", "../diary.txt", "link.txt")) {
                System.out.println(name);
                show("careless:", Main::readCareless,
                        pub, name);
                show("safe:    ", Main::readSafe,
                        pub, name);
            }
        } finally {
            for (var path : List.of(link, cat, pub,
                    diary, dir)) {
                Files.deleteIfExists(path);
            }
        }
    }
}
