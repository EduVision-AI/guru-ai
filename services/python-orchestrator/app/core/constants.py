from enum import Enum


class Roles(str, Enum):
    student = "student"
    teacher = "teacher"
    admin = "admin"


class Permissions(str, Enum):
    auth_self = "auth:self"
    session_read = "session:read"
    session_manage = "session:manage"
    admin_access = "admin:access"


ROLE_PERMISSIONS = {
    Roles.student.value: {Permissions.auth_self.value, Permissions.session_read.value},
    Roles.teacher.value: {
        Permissions.auth_self.value,
        Permissions.session_read.value,
    },
    Roles.admin.value: {
        Permissions.auth_self.value,
        Permissions.session_read.value,
        Permissions.session_manage.value,
        Permissions.admin_access.value,
    },
}


class AuditEvent(str, Enum):
    register = "register"
    login = "login"
    logout = "logout"
    failed_login = "failed_login"
    token_refresh = "token_refresh"
    account_lock = "account_lock"
    password_change = "password_change"
    suspicious_activity = "suspicious_activity"
