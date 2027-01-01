package com.example.pigura;

import jakarta.servlet.http.HttpServlet;
import jakarta.servlet.http.HttpServletRequest;
import jakarta.servlet.http.HttpServletResponse;
import java.io.IOException;

// region servlet
class PageServlet extends HttpServlet {
    private final int status;
    private final String body;

    PageServlet(int status, String body) {
        this.status = status;
        this.body = body;
    }

    @Override
    protected void service(HttpServletRequest request, HttpServletResponse response)
            throws IOException {
        response.setContentType("text/html; charset=utf-8");
        response.setStatus(status);
        response.getWriter().print(body);
    }
}
// endregion
