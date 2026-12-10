import { useCallback, useEffect, useRef, useState } from 'react';

import { adminChangeUserPassword, adminDeleteUser, changeUserRole, listAllClients, type ClientResponse } from '../../api/api';
import { handleRequestError } from '../../api/fieldErrors';
import { requestErrorText, serverErrorText } from '../../api/serverError';
import { useTranslation } from '../../context/useTranslation';

import Frame from '../common/Frame/Frame';
import GenericTable from '../common/GenericTable/GenericTable';
import UserInspectCard from '../UserInspectCard/UserInspectCard';
import ConfirmDeleteDialog from '../ConfirmDeleteDialog/ConfirmDeleteDialog';
import ConfirmRoleDialog from '../ConfirmRoleDialog/ConfirmRoleDialog';
import NewPasswordDialog from '../NewPasswordDialog/NewPasswordDialog';
import ConfirmPasswordChangeDialog from '../ConfirmPasswordChangeDialog/ConfirmPasswordChangeDialog';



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
    const [showPasswordDialog, setShowPasswordDialog] = useState(false);
    const [showConfirmPasswordDialog, setShowConfirmPasswordDialog] = useState(false);
    // The pending new password lives only between Apply and the admin's confirmation.
    const newPassword = useRef("");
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

    const showError = (text: string) => {
        setPopupMessage(text);
        setShowPopup(true);
    };

    const handleAdminDeleteUserRequest = async (adminPassword: string) => {
        try {
            const resp = await adminDeleteUser(targetClient.Email, adminPassword);
            if (resp.Success) {
                setPopupMessage(t("notification.success"));
                void updateUserListHandler();
            } else {
                setPopupMessage(serverErrorText(t, resp));
            }
            setShowDeleteDialog(false);
            setShowUserCard(false);
        } catch (error: unknown) {
            handleRequestError(error, { Password: "confirm-delete-password" }, () => showError(requestErrorText(t, error)));
            return;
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
                setPopupMessage(serverErrorText(t, resp));
            }
            setShowRoleDialog(false);
            setShowUserCard(false);
        } catch (error: unknown) {
            handleRequestError(error, { Password: "confirm-role-password" }, () => showError(requestErrorText(t, error)));
            return;
        }
        setShowPopup(true);
    }

    const handlePasswordApply = (password: string) => {
        newPassword.current = password;
        setShowPasswordDialog(false);
        setShowConfirmPasswordDialog(true);
    }

    const closePasswordDialogs = () => {
        newPassword.current = "";
        setShowPasswordDialog(false);
        setShowConfirmPasswordDialog(false);
    }

    const handleChangePasswordRequest = async (adminPassword: string) => {
        try {
            const resp = await adminChangeUserPassword(targetClient.Email, newPassword.current, adminPassword);
            if (resp.Success) {
                setPopupMessage(t("notification.success"));
            } else {
                setPopupMessage(serverErrorText(t, resp));
            }
            closePasswordDialogs();
            setShowUserCard(false);
        } catch (error: unknown) {
            handleRequestError(error, { Password: "confirm-password-change-password" }, () => {
                closePasswordDialogs();
                showError(requestErrorText(t, error));
            });
            return;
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
                onChangePassword={ ()=>setShowPasswordDialog(true) }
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
            <NewPasswordDialog
                hidden={!showPasswordDialog}
                idPrefix="admin"
                title={t("user.change password for", {name: targetClient.Email})}
                onApply={handlePasswordApply}
                onCancel={closePasswordDialogs}
            />
            <ConfirmPasswordChangeDialog
                hidden={!showConfirmPasswordDialog}
                userName={targetClient.Email}
                onConfirm={handleChangePasswordRequest}
                onCancel={closePasswordDialogs}
            />
        </>
    );
};

export default UserListView;
