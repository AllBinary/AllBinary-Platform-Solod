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
// jclass AuthenticationRequestHelper extends TagHelper
// jfield AuthenticationRequestHelper logUtil abeClientInformation weblisketSession request
var AuthenticationRequestHelper__sinit int64 = 0
func AuthenticationRequestHelper__clinit() int64 {
	if (AuthenticationRequestHelper__sinit != 0) {
		return 0
	}
	AuthenticationRequestHelper__sinit = 1
	TagHelper__clinit()
	return 0
	return 0
}
func AuthenticationRequestHelper__initFields(this int64) int64 {
	AuthenticationRequestHelper__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	AuthenticationRequestHelper__uset_abeClientInformation(this, ServiceClientInformationInterfaceFactory__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func AuthenticationRequestHelper__init_2(this int64, p_hashMap int64, p_pageContext int64) int64 {
	var l_hashMap int64 = p_hashMap
	_ = l_hashMap
	var l_pageContext int64 = p_pageContext
	_ = l_pageContext
	TagHelper__init_0(this)
	if (jexc != 0) {
		return 0
	}
	AuthenticationRequestHelper__initFields(this)
	AuthenticationRequestHelper__uset_weblisketSession(this, WeblisketSession__new_2(l_hashMap, l_pageContext))
	if (jexc != 0) {
		return 0
	}
	AuthenticationRequestHelper__uset_request(this, jm_getRequest_0(l_pageContext))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func AuthenticationRequestHelper__new_2(p_hashMap int64, p_pageContext int64) int64 {
	AuthenticationRequestHelper__clinit()
	var this int64 = jnew(jcid_AuthenticationRequestHelper, jsize_AuthenticationRequestHelper)
	_ = this
	AuthenticationRequestHelper__init_2(this, p_hashMap, p_pageContext)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func AuthenticationRequestHelper__init_b_2(this int64, p_hashMap int64, p_httpServletRequest int64) int64 {
	var l_hashMap int64 = p_hashMap
	_ = l_hashMap
	var l_httpServletRequest int64 = p_httpServletRequest
	_ = l_httpServletRequest
	TagHelper__init_0(this)
	if (jexc != 0) {
		return 0
	}
	AuthenticationRequestHelper__initFields(this)
	AuthenticationRequestHelper__uset_weblisketSession(this, WeblisketSession__new_2(l_hashMap, l_httpServletRequest))
	if (jexc != 0) {
		return 0
	}
	AuthenticationRequestHelper__uset_request(this, l_httpServletRequest)
	return 0
	return 0
}
func AuthenticationRequestHelper__new_b_2(p_hashMap int64, p_httpServletRequest int64) int64 {
	AuthenticationRequestHelper__clinit()
	var this int64 = jnew(jcid_AuthenticationRequestHelper, jsize_AuthenticationRequestHelper)
	_ = this
	AuthenticationRequestHelper__init_b_2(this, p_hashMap, p_httpServletRequest)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func AuthenticationRequestHelper__m_generateNewPassword_0(this int64) int64 {
	if jt(jb((jt(jb((AuthenticationRequestHelper__uget_weblisketSession(this) != 0))) && jt(jb((jm_getId_0(AuthenticationRequestHelper__uget_weblisketSession(this)) != 0)))))) {
		var l_startIndex int64 = jm_length_0(jm_getId_0(AuthenticationRequestHelper__uget_weblisketSession(this)))
		_ = l_startIndex
		if (jexc != 0) {
			return 0
		}
		if jt(jb((l_startIndex >= 8))) {
			return jm_substring_1__hI(jm_getId_0(AuthenticationRequestHelper__uget_weblisketSession(this)), ji((l_startIndex - 8)))
		} else {
			jthrow(Exception__new_1(jr_literal(&jls_ef1e27595647, "Error Generating New Password")))
			if (jexc != 0) {
				return 0
			}
		}
	} else {
		jthrow(Exception__new_1(jr_literal(&jls_bdeaa2746c03, "No Session Available For Generating New Password")))
		if (jexc != 0) {
			return 0
		}
	}
	return 0
	return 0
}
func AuthenticationRequestHelper__m_newPassword_0(this int64) int64 {
	for {
		var l_userName int64 = jm_getParameter_1__hS(AuthenticationRequestHelper__uget_request(this), WeblisketSessionData__sget_REMOVABLEUSERNAME())
		_ = l_userName
		if (jexc != 0) {
			break
		}
		var l_email int64 = jm_getParameter_1__hS(AuthenticationRequestHelper__uget_request(this), UserData__sget_MAINEMAIL())
		_ = l_email
		if (jexc != 0) {
			break
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_TAGHELPER(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(AuthenticationRequestHelper__uget_logUtil(this), jr_concat(jr_literal(&jls_959e9127f2f5, "Generating New Password For: "), l_userName), this, jr_literal(&jls_df3804c4481e, "newPassword()"))
			if (jexc != 0) {
				break
			}
		}
		var l_userEntityInterface int64 = UserEntityFactory__s_getInstance_0()
		_ = l_userEntityInterface
		if (jexc != 0) {
			break
		}
		var l_userInterface int64 = jm_getUser_1__hS(l_userEntityInterface, l_userName)
		_ = l_userInterface
		if (jexc != 0) {
			break
		}
		if jt(jb((jm_compareTo_1__hS(jm_getMainEmail_0(l_userInterface), l_email) != 0))) {
			if jt(jb((jt(jb((jm_getSecondaryEmail_0(l_userInterface) != 0))) && jt(jb((jm_compareTo_1__hS(jm_getSecondaryEmail_0(l_userInterface), l_email) != 0)))))) {
				if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_TAGHELPER(LogConfigTypeFactory__s_getInstance_0()))) {
					jm_putF_3__hSOS(AuthenticationRequestHelper__uget_logUtil(this), jr_literal(&jls_c1c411e86787, "Requested Email Is Not In User Profile"), this, jr_literal(&jls_df3804c4481e, "newPassword()"))
					if (jexc != 0) {
						break
					}
				}
				return 0
			}
		}
		var l_newPassword int64 = jm_generateNewPassword_0(this)
		_ = l_newPassword
		if (jexc != 0) {
			break
		}
		jm_setPassword_1__hS(l_userInterface, l_newPassword)
		if (jexc != 0) {
			break
		}
		var l_newPasswordHashMap int64 = jm_toPasswordHashMap_0(l_userInterface)
		_ = l_newPasswordHashMap
		if (jexc != 0) {
			break
		}
		jm_update_2__hSO(UserEntityFactory__s_getInstance_0(), l_userName, l_newPasswordHashMap)
		if (jexc != 0) {
			break
		}
		jm_process_0(NewPasswordEmail__new_3(AuthenticationRequestHelper__uget_abeClientInformation(this), l_userInterface, l_newPassword))
		if (jexc != 0) {
			break
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_TAGHELPER(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(AuthenticationRequestHelper__uget_logUtil(this), jr_concat(jr_literal(&jls_ef631928d3d7, "Generated New Password For: "), l_userName), this, jr_literal(&jls_df3804c4481e, "newPassword()"))
			if (jexc != 0) {
				break
			}
		}
		return 1
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_TAGHELPERERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(AuthenticationRequestHelper__uget_logUtil(this), jgetf_EXCEPTION(AuthenticationRequestHelper__uget_commonStrings(this)), this, jr_literal(&jls_df3804c4481e, "newPassword()"), l_e)
			if (jexc != 0) {
				return 0
			}
		}
		return 0
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func AuthenticationRequestHelper__m_changePassword_0(this int64) int64 {
	for {
		var l_userName int64 = jm_getParameter_1__hS(AuthenticationRequestHelper__uget_request(this), WeblisketSessionData__sget_REMOVABLEUSERNAME())
		_ = l_userName
		if (jexc != 0) {
			break
		}
		var l_passwordString int64 = jm_getParameter_1__hS(AuthenticationRequestHelper__uget_request(this), WeblisketSessionData__sget_REMOVABLEPASSWORD())
		_ = l_passwordString
		if (jexc != 0) {
			break
		}
		var l_newPassword int64 = jm_getParameter_1__hS(AuthenticationRequestHelper__uget_request(this), WeblisketSessionData__sget_REMOVABLENEWPASSWORD())
		_ = l_newPassword
		if (jexc != 0) {
			break
		}
		var l_newReenteredPassword int64 = jm_getParameter_1__hS(AuthenticationRequestHelper__uget_request(this), WeblisketSessionData__sget_REMOVABLEREENTERNEWPASSWORD())
		_ = l_newReenteredPassword
		if (jexc != 0) {
			break
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_TAGHELPER(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(AuthenticationRequestHelper__uget_logUtil(this), jr_concat(jr_literal(&jls_7d63bcb43429, "Changing Password For User: "), l_userName), this, jr_literal(&jls_d8ae5a18f0dc, "changePassword()"))
			if (jexc != 0) {
				break
			}
		}
		var l_password int64 = Password__new_1(l_newPassword)
		_ = l_password
		if (jexc != 0) {
			break
		}
		if jt(jnot(jm_booleanValue_0(jm_isValid_0(l_password)))) {
			if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_TAGHELPER(LogConfigTypeFactory__s_getInstance_0()))) {
				jm_putF_3__hSOS(AuthenticationRequestHelper__uget_logUtil(this), jr_literal(&jls_8c48b73955b5, "New Password Is Not Valid"), this, jr_literal(&jls_d8ae5a18f0dc, "changePassword()"))
				if (jexc != 0) {
					break
				}
			}
			return 0
		}
		if jt(jb((jm_compareTo_1__hS(l_newPassword, l_newReenteredPassword) != 0))) {
			if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_TAGHELPER(LogConfigTypeFactory__s_getInstance_0()))) {
				jm_putF_3__hSOS(AuthenticationRequestHelper__uget_logUtil(this), jr_literal(&jls_2fd1a2eaaf45, "New Password Fields Do Not Match"), this, jr_literal(&jls_d8ae5a18f0dc, "changePassword()"))
				if (jexc != 0) {
					break
				}
			}
			return 0
		}
		var l_sessionPassword int64 = jm_getPassword_0(AuthenticationRequestHelper__uget_weblisketSession(this))
		_ = l_sessionPassword
		if (jexc != 0) {
			break
		}
		var l_userEntityInterface int64 = UserEntityFactory__s_getInstance_0()
		_ = l_userEntityInterface
		if (jexc != 0) {
			break
		}
		var l_userInterface int64 = jm_getUser_1__hS(l_userEntityInterface, l_userName)
		_ = l_userInterface
		if (jexc != 0) {
			break
		}
		var l_login int64 = jm_login_2__hSS(l_userEntityInterface, l_userName, l_passwordString)
		_ = l_login
		if (jexc != 0) {
			break
		}
		if jt(jb((jm_compareTo_1__hS(l_login, GLOBALS2__sget_LOGINSUCCESS()) == 0))) {
			if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_TAGHELPER(LogConfigTypeFactory__s_getInstance_0()))) {
				jm_putF_3__hSOS(AuthenticationRequestHelper__uget_logUtil(this), jr_literal(&jls_59ca0318306a, "Authentication Successful"), this, jr_literal(&jls_d8ae5a18f0dc, "changePassword()"))
				if (jexc != 0) {
					break
				}
			}
			var l_newPasswordHashMap int64 = jm_toHashMap_1__hN(l_password, 0)
			_ = l_newPasswordHashMap
			if (jexc != 0) {
				break
			}
			jm_update_2__hSO(UserEntityFactory__s_getInstance_0(), l_userName, l_newPasswordHashMap)
			if (jexc != 0) {
				break
			}
			jm_process_0(NewPasswordEmail__new_3(AuthenticationRequestHelper__uget_abeClientInformation(this), l_userInterface, l_newPassword))
			if (jexc != 0) {
				break
			}
			return 1
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_TAGHELPER(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(AuthenticationRequestHelper__uget_logUtil(this), jr_literal(&jls_f3293e5a49fe, "Authentication Failed"), this, jr_literal(&jls_d8ae5a18f0dc, "changePassword()"))
			if (jexc != 0) {
				break
			}
		}
		return 0
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_TAGHELPERERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(AuthenticationRequestHelper__uget_logUtil(this), jr_literal(&jls_f3293e5a49fe, "Authentication Failed"), this, jr_literal(&jls_d8ae5a18f0dc, "changePassword()"), l_e)
			if (jexc != 0) {
				return 0
			}
		}
		return 0
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func AuthenticationRequestHelper__m_isRoleValid_3__pSSO(this int64, p_userName int64, p_password int64, p_roles int64) int64 {
	var l_userName int64 = p_userName
	_ = l_userName
	var l_password int64 = p_password
	_ = l_password
	var l_roles int64 = p_roles
	_ = l_roles
	for {
		var l_userEntityInterface int64 = UserEntityFactory__s_getInstance_0()
		_ = l_userEntityInterface
		if (jexc != 0) {
			break
		}
		var l_userInterface int64 = jm_getUser_1__hS(l_userEntityInterface, l_userName)
		_ = l_userInterface
		if (jexc != 0) {
			break
		}
		if jt(jb((jm_getRole_0(l_userInterface) == 0))) {
			if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_TAGHELPER(LogConfigTypeFactory__s_getInstance_0()))) {
				jm_putF_3__hSOS(AuthenticationRequestHelper__uget_logUtil(this), jr_concat(jr_concat(jr_concat(jr_literal(&jls_334d91a5ccd8, "Role is null: "), jr_strOf(jm_getRole_0(l_userInterface))), jr_literal(&jls_5d8e09a78b18, " Valid Roles: ")), jm_toString_0(l_roles)), this, jr_literal(&jls_ac07f07fe93a, "isRoleValid()"))
				if (jexc != 0) {
					break
				}
			}
			return 0
		}
		var l_basicUserRoleArray int64 = jm_toArray_0(l_roles)
		_ = l_basicUserRoleArray
		if (jexc != 0) {
			break
		}
		var l_size int64 = jr_alen(l_basicUserRoleArray)
		_ = l_size
		{
			var l_index int64 = 0
			_ = l_index
			var jfirst_N76388 bool = true
			_ = jfirst_N76388
			for {
				if (!jfirst_N76388) {
					l_index = ji((l_index + 1))
				}
				jfirst_N76388 = false
				if (!jt(jb((l_index < l_size)))) {
					break
				}
				var l_nextRole int64 = jr_aget(l_basicUserRoleArray, l_index)
				_ = l_nextRole
				if (jexc != 0) {
					break
				}
				if jt(jm_equals_1__hO(jm_getBasicUserRole_0(jm_getRole_0(l_userInterface)), l_nextRole)) {
					jm_validateSession_1__hO(l_userInterface, AuthenticationRequestHelper__uget_weblisketSession(this))
					if (jexc != 0) {
						break
					}
					jm_removeAttribute_1__hS(AuthenticationRequestHelper__uget_request(this), WeblisketSessionData__sget_REMOVABLEUSERNAME())
					if (jexc != 0) {
						break
					}
					jm_removeAttribute_1__hS(AuthenticationRequestHelper__uget_request(this), WeblisketSessionData__sget_REMOVABLEPASSWORD())
					if (jexc != 0) {
						break
					}
					return 1
				}
			}
		}
		if (jexc != 0) {
			break
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_TAGHELPER(LogConfigTypeFactory__s_getInstance_0()))) {
			var l_stringBuffer int64 = StringMaker__new_0()
			_ = l_stringBuffer
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_ff23a02cc834, "Role is not valid: "))
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, jm_toString_0(jm_getRole_0(l_userInterface)))
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_5d8e09a78b18, " Valid Roles: "))
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, jm_toString_0(l_roles))
			if (jexc != 0) {
				break
			}
			jm_putF_3__hSOS(AuthenticationRequestHelper__uget_logUtil(this), jm_toString_0(l_stringBuffer), this, jr_literal(&jls_ac07f07fe93a, "isRoleValid()"))
			if (jexc != 0) {
				break
			}
		}
		return 0
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_TAGHELPERERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(AuthenticationRequestHelper__uget_logUtil(this), jgetf_EXCEPTION(AuthenticationRequestHelper__uget_commonStrings(this)), this, jr_literal(&jls_ac07f07fe93a, "isRoleValid()"), l_e)
			if (jexc != 0) {
				return 0
			}
		}
		return 0
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
var jls_ef1e27595647 int64 = 0
var jls_bdeaa2746c03 int64 = 0
var jls_959e9127f2f5 int64 = 0
var jls_df3804c4481e int64 = 0
var jls_c1c411e86787 int64 = 0
var jls_ef631928d3d7 int64 = 0
var jls_7d63bcb43429 int64 = 0
var jls_d8ae5a18f0dc int64 = 0
var jls_8c48b73955b5 int64 = 0
var jls_2fd1a2eaaf45 int64 = 0
var jls_59ca0318306a int64 = 0
var jls_f3293e5a49fe int64 = 0
var jls_334d91a5ccd8 int64 = 0
var jls_5d8e09a78b18 int64 = 0
var jls_ac07f07fe93a int64 = 0
var jls_ff23a02cc834 int64 = 0

