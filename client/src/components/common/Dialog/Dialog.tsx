import Frame from '../Frame/Frame';
import './Dialog.css';
import type { ReactNode } from 'react';
import { useEscape } from '../useEscape';


interface Props {
    children?: ReactNode;
    className?: string;
    hidden?: boolean;
    /** Called when Esc is pressed while this is the topmost open dialog. */
    onEscape?: () => void;
}

function Dialog({children, className, hidden, onEscape}: Props) {
  useEscape(!hidden, onEscape);

  return(
    <Frame className={className==undefined ? "dialog" : `dialog ${className}`} hidden={ hidden }>
        {children}
    </Frame>
  )
}

export default Dialog;
