import { useMemo } from 'react';
import { marked, type MarkedOptions } from 'marked';
import DOMPurify from 'dompurify';
import './MarkdownRenderer.css';

const options: MarkedOptions = {
    async: false,
    breaks: true,
    gfm: true,
    silent: true
}

interface Props {
  /** Markdown string to render */
  content: string;

  /** Optional class name for the wrapper element */
  className?: string;
}

function MarkdownRenderer({content, className}: Props) {
    // `useMemo` keeps the expensive parse step from running on every render
    const html = useMemo(() => {
        const raw = marked.parse(content, options);
        return DOMPurify.sanitize(raw as string);
    }, [content]);

    const classes = className ? `markdown-content ${className}` : 'markdown-content';

    return (
        <div
            className={classes}
            dangerouslySetInnerHTML={{ __html: html }}
        />
    );
};

export default MarkdownRenderer
