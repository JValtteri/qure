import { useCallback, useEffect, useRef, useState } from 'react';

import { adminDeleteUser, changeUserRole, listAllClients, type ClientResponse } from '../../api/api';
import { markValidationFields, requestErrorMessage } from '../../api/fieldErrors';
import { useTranslation } from '../../context/useTranslation';

import Frame from '../common/Frame/Frame';
import GenericTable from '../common/GenericTable/GenericTable';
import UserInspectCard from '../UserInspectCard/UserInspectCard';
import ConfirmDeleteDialog from '../ConfirmDeleteDialog/ConfirmDeleteDialog';
import ConfirmRoleDialog from '../ConfirmRoleDialog/ConfirmRoleDialog';



interface Props {
    active: boolean;
    setShowPopup: (value: React.SetStateAction<boolean>) => void
    setPopupMessage: (value: React.SetStateAction<string>) => void;
}

function UserListView({active, setShowPopup, setPopupMessage}: Props) {
    const { t } = useTranslation();

    const [data, setData] = useState(new Array<ClientResponse>());
    const [targetClient, setTargetClient] = useState({} as ClientResponse); // ClientResponse
    const [showUserCard, setShowUserCard] = useState(false);
    const [showDeleteDialog, setShowDeleteDialog] = useState(false);
    const [showRoleDialog, setShowRoleDialog] = useState(false);
    const [newRole, setNewRole] = useState("none");
    const clientGeneration = useRef(0);

    const updateUserListHandler = useCallback(() => {
        const request = ++clientGeneration.current;
        return listAllClients()
            .then(value => {
                if (request === clientGeneration.current && value != null) {
                    setData(value);
                }
            })
            .catch((error: unknown) => {
                console.warn(error instanceof Error ? error.message : String(error));
            });
    }, []);

    useEffect(() => {
        if (active) {
            void updateUserListHandler();
        }
    }, [active, updateUserListHandler]);

    const handleRowClick = (line: ClientResponse) => {
        setTargetClient(line);
        setShowUserCard(true)
    };

    const handleRoleChange = (role: string) => {
        setShowRoleDialog(true);
        setNewRole(role);
    }

    const handleAdminDeleteUserRequest = async (adminPassword: string) => {
        try {
            const resp = await adminDeleteUser(targetClient.Email, adminPassword);
            if (resp.Success) {
                setPopupMessage("Success");
                void updateUserListHandler();
            } else {
                setPopupMessage(`Error: ${resp.Error}`);
            }
            setShowDeleteDialog(false);
            setShowUserCard(false);
        } catch (error: unknown) {
            const message = requestErrorMessage(error);
            const fieldError = markValidationFields(error, { Password: "confirm-delete-password" });
            console.warn(message);
            if (fieldError) {
                return;
            }
            setPopupMessage(`Error: ${message}`);
        }
        setShowPopup(true);
    }

    const handleChangeRoleRequest = async (adminPassword: string) => {
        try {
            const resp = await changeUserRole(targetClient.Email, newRole, adminPassword);
            if (resp.Success) {
                setPopupMessage(t("notification.success"));
                void updateUserListHandler();
            } else {
                setPopupMessage(t(`Error: ${resp.Error}`));
            }
            setShowRoleDialog(false);
            setShowUserCard(false);
        } catch (error: unknown) {
            const message = requestErrorMessage(error);
            const fieldError = markValidationFields(error, { Password: "confirm-role-password" });
            console.warn(message);
            if (fieldError) {
                return;
            }
            setPopupMessage(t(`Error: ${message}`));
        }
        setShowPopup(true);
    }

    return (
        <>
            <Frame>
                <div className="table-container">
                    <h2>{t("tools.all users")}</h2>
                    <GenericTable
                        data={data}
                        columns={['Email', 'Role', 'CreatedDt']}
                        onRowClick={handleRowClick}
                        filterable={true}
                        sortable={true}
                        interpretBigNumbersAs='date'
                    />
                </div>
            </Frame>
            <UserInspectCard
                key={targetClient.Id}
                client={targetClient}
                hidden={!showUserCard}
                onDelete={ ()=>setShowDeleteDialog(true) }
                onRoleChange={ handleRoleChange }
                onClose={()=>setShowUserCard(false)}
            />
            <ConfirmDeleteDialog
                hidden={!showDeleteDialog}
                userName={targetClient.Email}
                onConfirmDelete={handleAdminDeleteUserRequest}
                onCancel={ ()=>setShowDeleteDialog(false) }
            />
            <ConfirmRoleDialog
                hidden={!showRoleDialog}
                userName={targetClient.Email}
                role={newRole}
                onConfirm={handleChangeRoleRequest}
                onCancel={ () => {
                    setShowRoleDialog(false);
                }}
            />
        </>
    );
};

export default UserListView;
