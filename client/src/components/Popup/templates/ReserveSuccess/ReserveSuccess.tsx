import { useTranslation } from "../../../../context/useTranslation";
import { posixToDateAndTime } from "../../../../utils/utils";
import MarkdownRenderer from "../../../MarkdownRenderer/MarkdownRenderer";

interface Props {
    size: number;
    time: number;
    code: string;
    // Word the popup as a change to an existing reservation.
    modified?: boolean;
}

function ReserveSuccess({size, time, code, modified = false}: Props) {
    const {t} = useTranslation();
    return (
        <>
            <h3 className='centered'>
                {modified ? t("notification.reservation modified") : t("notification.reservation successfull")}
            </h3>
            <p className='centered'>
                <MarkdownRenderer content={t(modified ? "notification.modified places" : "notification.reserved places", {size: String(size), time: posixToDateAndTime(time)})} />
            </p>
            <label className="small-label">{t("notification.your id")}:</label>
            <p className="centered reservation-code">
                {code}
            </p>
        </>
    )
}

export default ReserveSuccess;
