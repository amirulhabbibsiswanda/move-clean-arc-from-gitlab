import http from "k6/http";
import { check } from "k6";

export default function () {
  const data = JSON.stringify({
    name: "wanda",
    password: "wanda123",
  });

  const params = {
    headers: {
      "Content-Type": "application/json",
    },
  };

  let res = http.post("http://localhost:8080/users/login", data, params);

  check(res, { "success login": (r) => r.status === 200 });
}
