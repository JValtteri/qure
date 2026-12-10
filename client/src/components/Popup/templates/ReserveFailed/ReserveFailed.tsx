import { useTranslation } from "../../../../context/useTranslation";

interface Props {
    message: string;    // already translated
}

function ReserveFailed({message}: Props) {
    const {t} = useTranslation();
    return (
        <>
            <h3 className='centered'>
                {t("error.reservation failed")}
            </h3>
            <p className='centered'>{message}</p>
        </>
    );
}

export default ReserveFailed;
