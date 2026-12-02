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
// jpackage admin.taghelpers
// jclass UserHelper extends Table
// jfield UserHelper logUtil hashMap pageContext request path portion
var UserHelper__sinit int64 = 0
func UserHelper__clinit() int64 {
	if (UserHelper__sinit != 0) {
		return 0
	}
	UserHelper__sinit = 1
	Table__clinit()
	return 0
	return 0
}
func UserHelper__initFields(this int64) int64 {
	UserHelper__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func UserHelper__init_2(this int64, p_hashMap int64, p_pageContext int64) int64 {
	var l_hashMap int64 = p_hashMap
	_ = l_hashMap
	var l_pageContext int64 = p_pageContext
	_ = l_pageContext
	Table__init_0(this)
	if (jexc != 0) {
		return 0
	}
	UserHelper__initFields(this)
	UserHelper__uset_hashMap(this, l_hashMap)
	UserHelper__uset_pageContext(this, l_pageContext)
	UserHelper__uset_request(this, jm_getRequest_0(l_pageContext))
	if (jexc != 0) {
		return 0
	}
	UserHelper__uset_path(this, jr_concat(URLGLOBALS__s_getMainPath_0(), jgetf_XSLPATH(FREEBLISKET_PATH_GLOBALS__s_getInstance_0())))
	if (jexc != 0) {
		return 0
	}
	UserHelper__uset_portion(this, Portion__new_1(l_hashMap))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func UserHelper__new_2(p_hashMap int64, p_pageContext int64) int64 {
	UserHelper__clinit()
	var this int64 = jnew(jcid_UserHelper, jsize_UserHelper)
	_ = this
	UserHelper__init_2(this, p_hashMap, p_pageContext)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func UserHelper__m_delete_0(this int64) int64 {
	for {
		var l_requestHashMap int64 = jm_toHashMap_0(RequestParams__new_1(UserHelper__uget_request(this)))
		_ = l_requestHashMap
		if (jexc != 0) {
			break
		}
		var l_userName int64 = UserName__new_1(l_requestHashMap)
		_ = l_userName
		if (jexc != 0) {
			break
		}
		jm_deleteWhere_2__hSS(UserEntityFactory__s_getInstance_0(), UserData__sget_USERNAME(), jm_get_0(l_userName))
		if (jexc != 0) {
			break
		}
		var l_stringBuffer int64 = StringMaker__new_0()
		_ = l_stringBuffer
		if (jexc != 0) {
			break
		}
		jm_append_1__hS(l_stringBuffer, jr_literal(&jls_f6729d197d51, "Successfully Removed the user with "))
		if (jexc != 0) {
			break
		}
		jm_append_1__hS(l_stringBuffer, UserData__sget_USERNAME())
		if (jexc != 0) {
			break
		}
		jm_append_1__hS(l_stringBuffer, jr_literal(&jls_5092420e388b, "="))
		if (jexc != 0) {
			break
		}
		jm_append_1__hS(l_stringBuffer, jm_get_0(l_userName))
		if (jexc != 0) {
			break
		}
		jm_append_1__hS(l_stringBuffer, jr_literal(&jls_0f137d95dce9, " from to the user table"))
		if (jexc != 0) {
			break
		}
		var l_success int64 = jm_toString_0(l_stringBuffer)
		_ = l_success
		if (jexc != 0) {
			break
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGS(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(UserHelper__uget_logUtil(this), l_success, this, jr_literal(&jls_096090baca91, "delete()"))
			if (jexc != 0) {
				break
			}
		}
		return l_success
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		var l_error int64 = jr_concat(jr_concat(jr_literal(&jls_f87d5c335bc8, "Failed to remove user with "), UserData__sget_USERNAME()), jr_literal(&jls_30d14f30ecdb, " from User table"))
		_ = l_error
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGSERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(UserHelper__uget_logUtil(this), jgetf_EXCEPTION(UserHelper__uget_commonStrings(this)), this, jr_literal(&jls_096090baca91, "delete()"), l_e)
			if (jexc != 0) {
				return 0
			}
		}
		return l_error
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func UserHelper__m_insert_0(this int64) int64 {
	for {
		var l_userInterface int64 = NewUserFactory__s_getInstance_2__hOO(UserHelper__uget_request(this), UserHelper__uget_hashMap(this))
		_ = l_userInterface
		if (jexc != 0) {
			break
		}
		var l_enable int64 = jm_get_1__hS(UserHelper__uget_hashMap(this), jgetf_ENABLE(EntryData__s_getInstance_0()))
		_ = l_enable
		if (jexc != 0) {
			break
		}
		if jt(jnot(jm_isEmpty_1__hS(StringValidationUtil__s_getInstance_0(), l_enable))) {
			jm_setEnable_1__hS(l_userInterface, l_enable)
			if (jexc != 0) {
				break
			}
		}
		var l_values int64 = jm_toVector_0(l_userInterface)
		_ = l_values
		if (jexc != 0) {
			break
		}
		jm_insert_1__hO(UserEntityFactory__s_getInstance_0(), l_values)
		if (jexc != 0) {
			break
		}
		var l_success int64 = jr_literal(&jls_f74c6bacb391, "New User Successfully added to the Users Table")
		_ = l_success
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGS(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(UserHelper__uget_logUtil(this), l_success, this, jr_literal(&jls_81b54e953c40, "add()"))
			if (jexc != 0) {
				break
			}
		}
		return l_success
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		var l_error int64 = jr_literal(&jls_305c7b3d27fa, "Failed to add User")
		_ = l_error
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGSERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(UserHelper__uget_logUtil(this), jgetf_EXCEPTION(UserHelper__uget_commonStrings(this)), this, jr_literal(&jls_81b54e953c40, "add()"), l_e)
			if (jexc != 0) {
				return 0
			}
		}
		return l_error
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func UserHelper__m_update_0(this int64) int64 {
	for {
		var l_user int64 = NewUserFactory__s_getInstance_2__hOO(UserHelper__uget_request(this), UserHelper__uget_hashMap(this))
		_ = l_user
		if (jexc != 0) {
			break
		}
		var l_values int64 = jm_toHashMap_0(l_user)
		_ = l_values
		if (jexc != 0) {
			break
		}
		jm_update_2__hSO(UserEntityFactory__s_getInstance_0(), jm_getUserName_0(l_user), l_values)
		if (jexc != 0) {
			break
		}
		var l_success int64 = jr_literal(&jls_f74c6bacb391, "New User Successfully added to the Users Table")
		_ = l_success
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGS(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(UserHelper__uget_logUtil(this), l_success, this, jr_literal(&jls_50014ca3a348, "update()"))
			if (jexc != 0) {
				break
			}
		}
		return l_success
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		var l_error int64 = jr_literal(&jls_305c7b3d27fa, "Failed to add User")
		_ = l_error
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGSERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(UserHelper__uget_logUtil(this), jgetf_EXCEPTION(UserHelper__uget_commonStrings(this)), this, jr_literal(&jls_50014ca3a348, "update()"), l_e)
			if (jexc != 0) {
				return 0
			}
		}
		return l_error
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func UserHelper__m_drop_0(this int64) int64 {
	for {
		var l_success int64 = jm_dropTable_0(UserEntityFactory__s_getInstance_0())
		_ = l_success
		if (jexc != 0) {
			break
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_TAGHELPER(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(UserHelper__uget_logUtil(this), l_success, this, jgetf_DROP(UserHelper__uget_commonStrings(this)))
			if (jexc != 0) {
				break
			}
		}
		return l_success
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		var l_error int64 = jr_literal(&jls_2417e9179415, "Failed to drop user table")
		_ = l_error
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_TAGHELPERERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(UserHelper__uget_logUtil(this), jgetf_EXCEPTION(UserHelper__uget_commonStrings(this)), this, jgetf_DROP(UserHelper__uget_commonStrings(this)), l_e)
			if (jexc != 0) {
				return 0
			}
		}
		return l_error
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func UserHelper__m_create_0(this int64) int64 {
	for {
		var l_success int64 = jm_createTable_0(UserEntityFactory__s_getInstance_0())
		_ = l_success
		if (jexc != 0) {
			break
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_TAGHELPER(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(UserHelper__uget_logUtil(this), l_success, this, jr_literal(&jls_b1bea21ead14, "create()"))
			if (jexc != 0) {
				break
			}
		}
		return l_success
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		var l_error int64 = jr_literal(&jls_b1bf06793be2, "Failed to create user table")
		_ = l_error
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_TAGHELPERERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(UserHelper__uget_logUtil(this), jgetf_EXCEPTION(UserHelper__uget_commonStrings(this)), this, jr_literal(&jls_b1bea21ead14, "create()"), l_e)
			if (jexc != 0) {
				return 0
			}
		}
		return l_error
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func UserHelper__m_restore_0(this int64) int64 {
	for {
		var l_success int64 = jr_literal(&jls_f06c9e679dc5, "Restore Successful")
		_ = l_success
		var l_result int64 = jm_restoreTable_2__hUO(AbSqlTableUtil__s_getInstance_0(), UserEntityFactory__s_getInstance_0(), UserHelper__uget_portion(this))
		_ = l_result
		if (jexc != 0) {
			break
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGS(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(UserHelper__uget_logUtil(this), l_success, this, jr_literal(&jls_9142d597c9f0, "restore()"))
			if (jexc != 0) {
				break
			}
		}
		return l_result
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		var l_error int64 = jr_literal(&jls_360090edc7b3, "Failed to restore backup")
		_ = l_error
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_TAGHELPERERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(UserHelper__uget_logUtil(this), jgetf_EXCEPTION(UserHelper__uget_commonStrings(this)), this, jr_literal(&jls_9142d597c9f0, "restore()"), l_e)
			if (jexc != 0) {
				return 0
			}
		}
		return l_error
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func UserHelper__m_backup_0(this int64) int64 {
	for {
		var l_success int64 = jr_literal(&jls_f06c9e679dc5, "Restore Successful")
		_ = l_success
		var l_result int64 = jm_backupTable_1__hU(AbSqlTableUtil__s_getInstance_0(), UserEntityFactory__s_getInstance_0())
		_ = l_result
		if (jexc != 0) {
			break
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_TAGHELPER(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(UserHelper__uget_logUtil(this), l_success, this, jr_literal(&jls_7e3f277eb64b, "backup()"))
			if (jexc != 0) {
				break
			}
		}
		return l_result
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		var l_error int64 = jr_literal(&jls_14fb5d966444, "Failed to make backup")
		_ = l_error
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_TAGHELPERERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(UserHelper__uget_logUtil(this), jgetf_EXCEPTION(UserHelper__uget_commonStrings(this)), this, jr_literal(&jls_7e3f277eb64b, "backup()"), l_e)
			if (jexc != 0) {
				return 0
			}
		}
		return l_error
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
var jls_f6729d197d51 int64 = 0
var jls_5092420e388b int64 = 0
var jls_0f137d95dce9 int64 = 0
var jls_096090baca91 int64 = 0
var jls_f87d5c335bc8 int64 = 0
var jls_30d14f30ecdb int64 = 0
var jls_f74c6bacb391 int64 = 0
var jls_81b54e953c40 int64 = 0
var jls_305c7b3d27fa int64 = 0
var jls_50014ca3a348 int64 = 0
var jls_2417e9179415 int64 = 0
var jls_b1bea21ead14 int64 = 0
var jls_b1bf06793be2 int64 = 0
var jls_f06c9e679dc5 int64 = 0
var jls_9142d597c9f0 int64 = 0
var jls_360090edc7b3 int64 = 0
var jls_7e3f277eb64b int64 = 0
var jls_14fb5d966444 int64 = 0

