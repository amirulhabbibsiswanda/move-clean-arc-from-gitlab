import { useEffect, useState } from "react";
import "./App.css";

interface IResGetBooks {
  cover: string;
  description: string;
  id: number;
  quantity: number;
  title: number;
  Author: IAuthor;
}
interface IAuthor {
  CreatedAt: string;
  Id: number;
  Name: string;
  UpdatedAt: string;
}

function App() {
  const [books, setBooks] = useState<IResGetBooks[]>();
  const fetchBooks = async () => {
    const res = await fetch("http://localhost:80/api/books/", {
      headers: {
        "Content-type": "application/json",
      },
    });
    if (!res.ok) {
    }
    // console.log(res, "res");

    const data: IResGetBooks[] = await res.json();
    console.log(data, "wkwk");
    setBooks(data);
    // console.log(data.);
    // console.log(data[0].);
  };

  useEffect(() => {
    fetchBooks();
  }, []);

  return (
    <div style={{ paddingInline: "1rem", paddingBlock: "1rem" }}>
      <div
        style={{
          display: "flex",
          flexDirection: "column",
          gap: "0.5rem",
        }}
      >
        {books &&
          books.map((el, i) => {
            return (
              <div style={{ border: "1px solid black" }} key={i}>
                <p>{el.title}</p>
                <p>{el.description}</p>
              </div>
            );
          })}
      </div>
    </div>
  );
}

export default App;
