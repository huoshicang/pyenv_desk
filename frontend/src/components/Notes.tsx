import type { ReactNode } from "react";

function Inline({ text }: { text: string }) {
  const parts = text.split(/(\*\*[^*]+\*\*|`[^`]+`)/g).filter(Boolean);
  return (
    <>
      {parts.map((part, i) => {
        if (part.startsWith("**") && part.endsWith("**") && part.length > 4) {
          return <strong key={i}>{part.slice(2, -2)}</strong>;
        }
        if (part.startsWith("`") && part.endsWith("`") && part.length > 2) {
          return (
            <code key={i} className="inline-code">
              {part.slice(1, -1)}
            </code>
          );
        }
        return <span key={i}>{part}</span>;
      })}
    </>
  );
}

// Notes renders the small subset of Markdown used by release notes.
export function Notes({ text }: { text: string }) {
  const out: ReactNode[] = [];
  let list: string[] = [];

  const flush = () => {
    if (list.length === 0) return;
    out.push(
      <ul className="notes-list" key={`ul-${out.length}`}>
        {list.map((item, i) => (
          <li key={i}>
            <Inline text={item} />
          </li>
        ))}
      </ul>
    );
    list = [];
  };

  text.split("\n").forEach((raw, i) => {
    const line = raw.trim();
    if (line.startsWith("- ")) {
      list.push(line.slice(2));
      return;
    }
    flush();
    if (line === "") return;
    if (line === "---") {
      out.push(<hr className="notes-hr" key={i} />);
      return;
    }
    if (line.startsWith("### ")) {
      out.push(
        <div className="notes-h3" key={i}>
          {line.slice(4)}
        </div>
      );
      return;
    }
    if (line.startsWith("## ")) {
      out.push(
        <div className="notes-h2" key={i}>
          {line.slice(3)}
        </div>
      );
      return;
    }
    if (line.startsWith("# ")) {
      out.push(
        <div className="notes-h1" key={i}>
          {line.slice(2)}
        </div>
      );
      return;
    }
    out.push(
      <p className="notes-p" key={i}>
        <Inline text={line} />
      </p>
    );
  });
  flush();

  return <div className="notes">{out}</div>;
}
