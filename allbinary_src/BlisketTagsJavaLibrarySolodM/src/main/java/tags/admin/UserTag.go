//
// *
// * AllBinary Open License Version 1
// * Copyright (c) 2011 AllBinary
// * 
// * By agreeing to this license you and any business entity you represent are
// * legally bound to the AllBinary Open License Version 1 legal agreement.
// * 
// * You may obtain the AllBinary Open License Version 1 legal agreement from
// * AllBinary or the root directory of AllBinary's AllBinary Platform repository.
// * 
// * Created By: Travis Berthelot
// *  
// 
// Generated Code Do Not Modify
// jpackage tags.admin
// jclass UserTag extends StoreValidationTransformTag
// jfield UserTag role
var UserTag__sinit int64 = 0
func UserTag__clinit() int64 {
	if (UserTag__sinit != 0) {
		return 0
	}
	UserTag__sinit = 1
	StoreValidationTransformTag__clinit()
	return 0
	return 0
}
func UserTag__initFields(this int64) int64 {
	return 0
	return 0
}
func UserTag__init_0(this int64) int64 {
	StoreValidationTransformTag__init_0(this)
	if (jexc != 0) {
		return 0
	}
	UserTag__initFields(this)
	return 0
	return 0
}
func UserTag__new_0() int64 {
	UserTag__clinit()
	var this int64 = jnew(jcid_UserTag, jsize_UserTag)
	_ = this
	UserTag__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func UserTag__m_setRole_1__pS(this int64, p_value int64) int64 {
	var l_value int64 = p_value
	_ = l_value
	UserTag__uset_role(this, l_value)
	jm_put_2__hSS(jm_getPropertiesHashMap_0(this), UserRoleData__sget_NAME(), UserTag__uget_role(this))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func UserTag__m_doStartTag_0(this int64) int64 {
	for {
		if jt(jb((jm_getCommand_0(this) != 0))) {
			if jt(jb((jm_compareTo_1__hS(jm_getCommand_0(this), GLOBALS2__sget_NEW()) == 0))) {
				jm_setName_1__hS(this, jr_literal(&jls_770d35e2c390, "New User View"))
				if (jexc != 0) {
					break
				}
				jm_setObjectFile_1__hS(this, jr_literal(&jls_14de056e30f6, "views.admin.user.NewUserView"))
				if (jexc != 0) {
					break
				}
			} else if jt(jb((jt(jb((jm_compareTo_1__hS(jm_getCommand_0(this), jgetf_INSERT(UserTag__uget_commonStrings(this))) == 0))) || jt(jb((jm_compareTo_1__hS(jm_getCommand_0(this), jgetf_INSERT_INTO(SqlStrings__s_getInstance_0())) == 0)))))) {
				jm_setName_1__hS(this, jr_literal(&jls_ce91a67f9517, "Add Validation User View"))
				if (jexc != 0) {
					break
				}
				jm_setObjectFile_1__hS(this, jr_literal(&jls_a22d8e3be46c, "views.admin.user.AddValidationUserView"))
				if (jexc != 0) {
					break
				}
			} else if jt(jb((jm_compareTo_1__hS(jm_getCommand_0(this), GLOBALS2__sget_VIEW()) == 0))) {
				jm_setName_1__hS(this, jr_literal(&jls_86e24b230cb1, "Validation User View"))
				if (jexc != 0) {
					break
				}
				jm_setObjectFile_1__hS(this, jr_literal(&jls_98b1462732cd, "views.admin.user.ViewValidationUserView"))
				if (jexc != 0) {
					break
				}
			} else if jt(jb((jm_compareTo_1__hS(jm_getCommand_0(this), GLOBALS2__sget_EDIT()) == 0))) {
				jm_setName_1__hS(this, jr_literal(&jls_86e24b230cb1, "Validation User View"))
				if (jexc != 0) {
					break
				}
				jm_setObjectFile_1__hS(this, jr_literal(&jls_8cc08f93b002, "views.admin.user.EditValidationUserView"))
				if (jexc != 0) {
					break
				}
			} else if jt(jb((jt(jb((jm_compareTo_1__hS(jm_getCommand_0(this), jgetf_UPDATE(UserTag__uget_commonStrings(this))) == 0))) || jt(jb((jm_compareTo_1__hS(jm_getCommand_0(this), jgetf_UPDATE(SqlStrings__s_getInstance_0())) == 0)))))) {
				jm_setName_1__hS(this, jr_literal(&jls_ba693cd22ff4, "Update Validation User View"))
				if (jexc != 0) {
					break
				}
				jm_setObjectFile_1__hS(this, jr_literal(&jls_1feca00cb883, "views.admin.user.UpdateValidationUserView"))
				if (jexc != 0) {
					break
				}
			} else if jt(jb((jm_compareTo_1__hS(jm_getCommand_0(this), jgetf_DELETE(UserTag__uget_commonStrings(this))) == 0))) {
				jm_setName_1__hS(this, jr_literal(&jls_07832990548b, "Delete Validation User View"))
				if (jexc != 0) {
					break
				}
				jm_setObjectFile_1__hS(this, jr_literal(&jls_80a15304d484, "views.admin.user.DeleteValidationUserView"))
				if (jexc != 0) {
					break
				}
			} else if jt(jb((jm_compareTo_1__hS(jm_getCommand_0(this), GLOBALS2__sget_BACKUP()) == 0))) {
				jthrow(Exception__new_1(jr_literal(&jls_ba533aa56c74, "View not implemented")))
				if (jexc != 0) {
					break
				}
			} else if jt(jb((jm_compareTo_1__hS(jm_getCommand_0(this), GLOBALS2__sget_RESTORE()) == 0))) {
				jthrow(Exception__new_1(jr_literal(&jls_ba533aa56c74, "View not implemented")))
				if (jexc != 0) {
					break
				}
			} else if jt(jb((jm_compareTo_1__hS(jm_getCommand_0(this), jgetf_DROP(UserTag__uget_commonStrings(this))) == 0))) {
				jthrow(Exception__new_1(jr_literal(&jls_ba533aa56c74, "View not implemented")))
				if (jexc != 0) {
					break
				}
			} else if jt(jb((jm_compareTo_1__hS(jm_getCommand_0(this), jgetf_CREATE(UserTag__uget_commonStrings(this))) == 0))) {
				jthrow(Exception__new_1(jr_literal(&jls_ba533aa56c74, "View not implemented")))
				if (jexc != 0) {
					break
				}
			} else {
				jthrow(Exception__new_1(jr_concat(jr_literal(&jls_c16a3d2490d5, "No Such View Command: "), jr_strOf(jm_getCommand_0(this)))))
				if (jexc != 0) {
					break
				}
			}
			return StoreValidationTransformTag__m_doStartTag_0(this)
		}
		jthrow(Exception__new_1(jr_literal(&jls_c86cc543c8f7, "Command Null")))
		if (jexc != 0) {
			break
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		AbResponseHandler__s_sendJspTagRedirect_2__hUU(UserTag__uget_pageContext(this), l_e)
		if (jexc != 0) {
			return 0
		}
		return UserTag__uget_SKIP_BODY(this)
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
var jls_770d35e2c390 int64 = 0
var jls_14de056e30f6 int64 = 0
var jls_ce91a67f9517 int64 = 0
var jls_a22d8e3be46c int64 = 0
var jls_86e24b230cb1 int64 = 0
var jls_98b1462732cd int64 = 0
var jls_8cc08f93b002 int64 = 0
var jls_ba693cd22ff4 int64 = 0
var jls_1feca00cb883 int64 = 0
var jls_07832990548b int64 = 0
var jls_80a15304d484 int64 = 0
var jls_ba533aa56c74 int64 = 0
var jls_c16a3d2490d5 int64 = 0
var jls_c86cc543c8f7 int64 = 0

