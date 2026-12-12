import { useTranslation } from "../../../../context/useTranslation";
import { posixToDateAndTime } from "../../../../utils/utils";
import MarkdownRenderer from "../../../MarkdownRenderer/MarkdownRenderer";

interface Props {
    size: number;
    confirmed: number
    time: number;
    code: string;
    // Word the popup as a change to an existing reservation.
    modified?: boolean;
}

function ReservePartial({size, confirmed, time, code, modified = false}: Props) {
    const {t} = useTranslation();
    return (
        <>
            <h3 className='centered'>
                {modified ? t("notification.modified queue") : t("notification.queue")}
            </h3>
            <p className='centered'>
                <MarkdownRenderer content={
                    t(modified ? "notification.modified partial" : "notification.reserved partial", {confirmed: String(confirmed), time: posixToDateAndTime(time)})
                } />
            </p>
            <p className='centered'>
                <MarkdownRenderer content={t("notification.in queue", {size: String(size-confirmed)})} />
            </p>
            <label className="small-label">{t("notification.your id")}:</label>
            <p className="centered reservation-code">
                {code}
            </p>
        </>
    )
}

export default ReservePartial;
