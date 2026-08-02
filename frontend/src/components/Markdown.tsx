import ReactMarkdown from "react-markdown";

export function Markdown({ children }: { children: string }) {
  return (
    <ReactMarkdown
      components={{
        p: ({ children }) => <p>{children}</p>,
        strong: ({ children }) => (
          <strong className="font-semibold text-black dark:text-zinc-50">
            {children}
          </strong>
        ),
        ul: ({ children }) => (
          <ul className="flex flex-col gap-1 list-disc pl-5">{children}</ul>
        ),
        ol: ({ children }) => (
          <ol className="flex flex-col gap-1 list-decimal pl-5">{children}</ol>
        ),
        li: ({ children }) => <li>{children}</li>,
      }}
    >
      {children}
    </ReactMarkdown>
  );
}
