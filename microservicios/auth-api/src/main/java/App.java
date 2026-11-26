import com.sun.net.httpserver.HttpExchange;
import com.sun.net.httpserver.HttpServer;
import java.net.InetSocketAddress;
import java.sql.*;
import java.util.regex.*;

public class App {
  static String url = "jdbc:sqlite:" + System.getenv().getOrDefault("DB_PATH", "/data/auth.db");

  static String campo(String json, String k) {
    Matcher m = Pattern.compile("\"" + k + "\"\\s*:\\s*\"([^\"]*)\"").matcher(json);
    return m.find() ? m.group(1) : "";
  }

  static void send(HttpExchange e, int code, String body) throws Exception {
    byte[] b = body.getBytes();
    e.getResponseHeaders().add("Content-Type", "application/json");
    e.sendResponseHeaders(code, b.length);
    e.getResponseBody().write(b);
    e.close();
  }

  public static void main(String[] args) throws Exception {
    Class.forName("org.sqlite.JDBC");
    try (Connection c = DriverManager.getConnection(url); Statement s = c.createStatement()) {
      s.execute("CREATE TABLE IF NOT EXISTS credenciales(usuario TEXT PRIMARY KEY, password TEXT)");
      s.execute("CREATE TABLE IF NOT EXISTS registros(id INTEGER PRIMARY KEY AUTOINCREMENT, usuario TEXT, valido INTEGER, fecha TEXT DEFAULT CURRENT_TIMESTAMP)");
      s.execute("INSERT OR IGNORE INTO credenciales VALUES('admin','1234')");
    }

    HttpServer srv = HttpServer.create(new InetSocketAddress(8001), 0);

    srv.createContext("/health", e -> {
      try { send(e, 200, "{\"status\":\"ok\"}"); } catch (Exception x) { x.printStackTrace(); }
    });

    srv.createContext("/login", e -> {
      try {
        String body = new String(e.getRequestBody().readAllBytes());
        String u = campo(body, "usuario"), p = campo(body, "password");
        try (Connection c = DriverManager.getConnection(url)) {
          PreparedStatement q = c.prepareStatement("SELECT 1 FROM credenciales WHERE usuario=? AND password=?");
          q.setString(1, u);
          q.setString(2, p);
          boolean ok = q.executeQuery().next();
          PreparedStatement r = c.prepareStatement("INSERT INTO registros(usuario,valido) VALUES(?,?)");
          r.setString(1, u);
          r.setInt(2, ok ? 1 : 0);
          r.executeUpdate();
          send(e, ok ? 200 : 401, "{\"valido\":" + ok + "}");
        }
      } catch (Exception x) { x.printStackTrace(); }
    });

    srv.start();
  }
}