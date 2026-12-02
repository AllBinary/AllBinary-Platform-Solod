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
// jpackage admin.tags
// jclass FileAuthenticationTag extends CustomTagSupport
// jfield FileAuthenticationTag logUtil attemptsInteger weblisketSession request command userName password newPassword authenticated sessionUserName role timeout roles
var FileAuthenticationTag__sinit int64 = 0
func FileAuthenticationTag__clinit() int64 {
	if (FileAuthenticationTag__sinit != 0) {
		return 0
	}
	FileAuthenticationTag__sinit = 1
	CustomTagSupport__clinit()
	return 0
	return 0
}
func FileAuthenticationTag__initFields(this int64) int64 {
	FileAuthenticationTag__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func FileAuthenticationTag__init_0(this int64) int64 {
	CustomTagSupport__init_0(this)
	if (jexc != 0) {
		return 0
	}
	FileAuthenticationTag__initFields(this)
	return 0
	return 0
}
func FileAuthenticationTag__new_0() int64 {
	FileAuthenticationTag__clinit()
	var this int64 = jnew(jcid_FileAuthenticationTag, jsize_FileAuthenticationTag)
	_ = this
	FileAuthenticationTag__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func FileAuthenticationTag__m_setCommand_1__pS(this int64, p_command int64) int64 {
	var l_command int64 = p_command
	_ = l_command
	FileAuthenticationTag__uset_command(this, l_command)
	return 0
	return 0
}
func FileAuthenticationTag__m_setUserName_1__pS(this int64, p_userName int64) int64 {
	var l_userName int64 = p_userName
	_ = l_userName
	FileAuthenticationTag__uset_userName(this, l_userName)
	return 0
	return 0
}
func FileAuthenticationTag__m_setPassword_1__pS(this int64, p_value int64) int64 {
	var l_value int64 = p_value
	_ = l_value
	FileAuthenticationTag__uset_password(this, l_value)
	return 0
	return 0
}
func FileAuthenticationTag__m_setNewPassword_1__pS(this int64, p_value int64) int64 {
	var l_value int64 = p_value
	_ = l_value
	FileAuthenticationTag__uset_newPassword(this, l_value)
	return 0
	return 0
}
func FileAuthenticationTag__m_setRoles_1__pO(this int64, p_values int64) int64 {
	var l_values int64 = p_values
	_ = l_values
	FileAuthenticationTag__uset_roles(this, l_values)
	return 0
	return 0
}
func FileAuthenticationTag__m_makeSessionValid_2__pOS(this int64, p_storedRole int64, p_userName int64) int64 {
	var l_storedRole int64 = p_storedRole
	_ = l_storedRole
	var l_userName int64 = p_userName
	_ = l_userName
	jm_setAuthenticated_0(FileAuthenticationTag__uget_weblisketSession(this))
	if (jexc != 0) {
		return 0
	}
	jm_setRole_1__hO(FileAuthenticationTag__uget_weblisketSession(this), l_storedRole)
	if (jexc != 0) {
		return 0
	}
	jm_setUserName_1__hS(FileAuthenticationTag__uget_weblisketSession(this), l_userName)
	if (jexc != 0) {
		return 0
	}
	jm_removeAttribute_1__hS(FileAuthenticationTag__uget_request(this), WeblisketSessionData__sget_REMOVABLEUSERNAME())
	if (jexc != 0) {
		return 0
	}
	jm_removeAttribute_1__hS(FileAuthenticationTag__uget_request(this), WeblisketSessionData__sget_REMOVABLEPASSWORD())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func FileAuthenticationTag__m_getFormData_0(this int64) int64 {
	FileAuthenticationTag__uset_authenticated(this, jm_getAuthentication_0(FileAuthenticationTag__uget_weblisketSession(this)))
	if (jexc != 0) {
		return 0
	}
	FileAuthenticationTag__uset_sessionUserName(this, jm_getUserName_0(FileAuthenticationTag__uget_weblisketSession(this)))
	if (jexc != 0) {
		return 0
	}
	FileAuthenticationTag__uset_role(this, jm_getRole_0(FileAuthenticationTag__uget_weblisketSession(this)))
	if (jexc != 0) {
		return 0
	}
	FileAuthenticationTag__uset_attemptsInteger(this, jm_getAttempts_0(FileAuthenticationTag__uget_weblisketSession(this)))
	if (jexc != 0) {
		return 0
	}
	FileAuthenticationTag__uset_timeout(this, jm_getTimeout_0(FileAuthenticationTag__uget_weblisketSession(this)))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func FileAuthenticationTag__m_nextAttempt_0(this int64) int64 {
	if jt(jb((jt(jb((FileAuthenticationTag__uget_attemptsInteger(this) != 0))) && jt(jb((jm_intValue_0(FileAuthenticationTag__uget_attemptsInteger(this)) > 0)))))) {
		jm_setAttempts_1__hO(FileAuthenticationTag__uget_weblisketSession(this), Integer__new_1(ji((jm_intValue_0(FileAuthenticationTag__uget_attemptsInteger(this)) + 1))))
		if (jexc != 0) {
			return 0
		}
	} else {
		jm_setAttempts_1__hO(FileAuthenticationTag__uget_weblisketSession(this), Integer__new_1(1))
		if (jexc != 0) {
			return 0
		}
	}
	return 0
	return 0
}
func FileAuthenticationTag__m_changePassword_0(this int64) int64 {
	for {
		var l_userName int64 = jm_getParameter_1__hS(FileAuthenticationTag__uget_request(this), WeblisketSessionData__sget_REMOVABLEUSERNAME())
		_ = l_userName
		if (jexc != 0) {
			break
		}
		var l_password int64 = jm_getParameter_1__hS(FileAuthenticationTag__uget_request(this), WeblisketSessionData__sget_REMOVABLEPASSWORD())
		_ = l_password
		if (jexc != 0) {
			break
		}
		var l_newPassword int64 = jm_getParameter_1__hS(FileAuthenticationTag__uget_request(this), WeblisketSessionData__sget_REMOVABLENEWPASSWORD())
		_ = l_newPassword
		if (jexc != 0) {
			break
		}
		var l_newReenteredPassword int64 = jm_getParameter_1__hS(FileAuthenticationTag__uget_request(this), WeblisketSessionData__sget_REMOVABLEREENTERNEWPASSWORD())
		_ = l_newReenteredPassword
		if (jexc != 0) {
			break
		}
		if jt(jb((jm_compareTo_1__hS(l_newPassword, l_newReenteredPassword) != 0))) {
			return 0
		}
		var l_installerInfo int64 = InstallerInfo__new_0()
		_ = l_installerInfo
		if (jexc != 0) {
			break
		}
		if jt(jm_isValid_2__hSS(l_installerInfo, l_userName, l_password)) {
			jm_setPassword_1__hS(l_installerInfo, l_newPassword)
			if (jexc != 0) {
				break
			}
			jm_write_0(l_installerInfo)
			if (jexc != 0) {
				break
			}
			jm_setUserName_1__hS(FileAuthenticationTag__uget_weblisketSession(this), l_userName)
			if (jexc != 0) {
				break
			}
			jm_setPassword_1__hS(FileAuthenticationTag__uget_weblisketSession(this), l_newPassword)
			if (jexc != 0) {
				break
			}
			return 1
		}
		return 0
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_LicensingException))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		jthrow(l_e)
		if (jexc != 0) {
			return 0
		}
	} else if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_JSPTAGERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(FileAuthenticationTag__uget_logUtil(this), jgetf_EXCEPTION(FileAuthenticationTag__uget_commonStrings(this)), this, jr_literal(&jls_e47c2580a657, "invalidateSession()"), l_e)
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
func FileAuthenticationTag__m_invalidateSession_0(this int64) int64 {
	for {
		jm_clear_0(FileAuthenticationTag__uget_weblisketSession(this))
		if (jexc != 0) {
			break
		}
		return jm_intValue_0(Integer__new_1(TagSupport__sget_EVAL_BODY_INCLUDE()))
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_JSPTAGERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(FileAuthenticationTag__uget_logUtil(this), jgetf_EXCEPTION(FileAuthenticationTag__uget_commonStrings(this)), this, jr_literal(&jls_e47c2580a657, "invalidateSession()"), l_e)
			if (jexc != 0) {
				return 0
			}
		}
		return TagSupport__sget_SKIP_BODY()
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func FileAuthenticationTag__m_isSessionOld_0(this int64) int64 {
	for {
		if jt(jb((FileAuthenticationTag__uget_role(this) != 0))) {
			var l_timeCreated int64 = jm_getCreationTime_0(FileAuthenticationTag__uget_weblisketSession(this))
			_ = l_timeCreated
			if (jexc != 0) {
				break
			}
			var l_sessionTimout int64 = jm_getSessionTimeout_0(FileAuthenticationTag__uget_role(this))
			_ = l_sessionTimout
			if (jexc != 0) {
				break
			}
			var l_calendar int64 = Calendar__s_getInstance_0()
			_ = l_calendar
			if (jexc != 0) {
				break
			}
			var l_timeFirst int64 = jlsub(jm_getTimeInMillis_0(l_calendar), l_sessionTimout)
			_ = l_timeFirst
			if (jexc != 0) {
				break
			}
			if jt(jb((l_timeFirst > l_timeCreated))) {
				if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_AUTHENTICATION(LogConfigTypeFactory__s_getInstance_0()))) {
					var l_stringBuffer int64 = StringMaker__new_0()
					_ = l_stringBuffer
					if (jexc != 0) {
						break
					}
					jm_append_1__hS(l_stringBuffer, jr_literal(&jls_13d439782d95, "Session Is Old - Timeout: "))
					if (jexc != 0) {
						break
					}
					jm_appendlong_1__hL(l_stringBuffer, l_sessionTimout)
					if (jexc != 0) {
						break
					}
					jm_append_1__hS(l_stringBuffer, jr_literal(&jls_cc8124250f78, " Eval: "))
					if (jexc != 0) {
						break
					}
					jm_appendlong_1__hL(l_stringBuffer, l_timeFirst)
					if (jexc != 0) {
						break
					}
					jm_append_1__hS(l_stringBuffer, jr_literal(&jls_0b37d87af13b, " > "))
					if (jexc != 0) {
						break
					}
					jm_appendlong_1__hL(l_stringBuffer, l_timeCreated)
					if (jexc != 0) {
						break
					}
					jm_putF_3__hSOS(FileAuthenticationTag__uget_logUtil(this), jm_toString_0(l_stringBuffer), this, jr_literal(&jls_620adcbcf06a, "isSessionOld()"))
					if (jexc != 0) {
						break
					}
				}
				return jm_booleanValue_0(1)
			}
		} else {
			if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_AUTHENTICATION(LogConfigTypeFactory__s_getInstance_0()))) {
				jm_putF_3__hSOS(FileAuthenticationTag__uget_logUtil(this), jr_literal(&jls_9644c5071395, "Role Is Not In Session"), this, jr_literal(&jls_620adcbcf06a, "isSessionOld()"))
				if (jexc != 0) {
					break
				}
			}
		}
		return jm_booleanValue_0(jm_isRarelyUsedSession_0(this))
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_JSPTAGERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(FileAuthenticationTag__uget_logUtil(this), jgetf_EXCEPTION(FileAuthenticationTag__uget_commonStrings(this)), this, jr_literal(&jls_620adcbcf06a, "isSessionOld()"), l_e)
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
func FileAuthenticationTag__m_isRarelyUsedSession_0(this int64) int64 {
	if jt(jb((FileAuthenticationTag__uget_role(this) != 0))) {
		var l_timeCreated int64 = jm_getCreationTime_0(FileAuthenticationTag__uget_weblisketSession(this))
		_ = l_timeCreated
		if (jexc != 0) {
			return 0
		}
		var l_lastAccess int64 = jm_getLastAccessedTime_0(FileAuthenticationTag__uget_weblisketSession(this))
		_ = l_lastAccess
		if (jexc != 0) {
			return 0
		}
		var l_timePassed int64 = jm_getSessionInactivityTimeout_0(FileAuthenticationTag__uget_role(this))
		_ = l_timePassed
		if (jexc != 0) {
			return 0
		}
		var l_calendar int64 = Calendar__s_getInstance_0()
		_ = l_calendar
		if (jexc != 0) {
			return 0
		}
		var l_timeFirst int64 = jlsub(jm_getTimeInMillis_0(l_calendar), l_lastAccess)
		_ = l_timeFirst
		if (jexc != 0) {
			return 0
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_AUTHENTICATION(LogConfigTypeFactory__s_getInstance_0()))) {
			var l_stringBuffer int64 = StringMaker__new_0()
			_ = l_stringBuffer
			if (jexc != 0) {
				return 0
			}
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_23bc640838d3, "Session Is Rarely Used - Timeout: "))
			if (jexc != 0) {
				return 0
			}
			jm_appendlong_1__hL(l_stringBuffer, l_lastAccess)
			if (jexc != 0) {
				return 0
			}
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_cc8124250f78, " Eval: "))
			if (jexc != 0) {
				return 0
			}
			jm_appendlong_1__hL(l_stringBuffer, l_timeFirst)
			if (jexc != 0) {
				return 0
			}
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_0b37d87af13b, " > "))
			if (jexc != 0) {
				return 0
			}
			jm_appendlong_1__hL(l_stringBuffer, l_timePassed)
			if (jexc != 0) {
				return 0
			}
			jm_putF_3__hSOS(FileAuthenticationTag__uget_logUtil(this), jm_toString_0(l_stringBuffer), this, jr_literal(&jls_88426bae55e4, "isRarelyUsedSession()"))
			if (jexc != 0) {
				return 0
			}
		}
	} else {
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_AUTHENTICATION(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(FileAuthenticationTag__uget_logUtil(this), jr_literal(&jls_9644c5071395, "Role Is Not In Session"), this, jr_literal(&jls_88426bae55e4, "isRarelyUsedSession()"))
			if (jexc != 0) {
				return 0
			}
		}
	}
	return 0
	return 0
	return 0
}
func FileAuthenticationTag__m_isRoleValid_0(this int64) int64 {
	for {
		jm_makeSessionValid_2__hUS(this, jgetf_INSTALLER(BasicUserRoleFactory__s_getInstance_0()), FileAuthenticationTag__uget_userName(this))
		if (jexc != 0) {
			break
		}
		return jm_booleanValue_0(1)
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_JSPTAGERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(FileAuthenticationTag__uget_logUtil(this), jgetf_EXCEPTION(FileAuthenticationTag__uget_commonStrings(this)), this, jr_literal(&jls_ac07f07fe93a, "isRoleValid()"), l_e)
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
func FileAuthenticationTag__m_validRole_0(this int64) int64 {
	for {
		var l_stringBuffer int64 = StringMaker__new_0()
		_ = l_stringBuffer
		if (jexc != 0) {
			break
		}
		jm_append_1__hS(l_stringBuffer, jr_literal(&jls_c9eb845a41f0, "Trying New login<p>"))
		if (jexc != 0) {
			break
		}
		return jm_toString_0(l_stringBuffer)
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		var l_error int64 = jr_literal(&jls_ce6bb3305656, "Failed to set valid role")
		_ = l_error
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_JSPTAGERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(FileAuthenticationTag__uget_logUtil(this), jgetf_EXCEPTION(FileAuthenticationTag__uget_commonStrings(this)), this, jr_literal(&jls_8bd5183711b0, "validRole()"), l_e)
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
func FileAuthenticationTag__m_invalidRole_0(this int64) int64 {
	for {
		jm_setAuthenticated_1__hZ(FileAuthenticationTag__uget_weblisketSession(this), 0)
		if (jexc != 0) {
			break
		}
		var l_stringBuffer int64 = StringMaker__new_0()
		_ = l_stringBuffer
		if (jexc != 0) {
			break
		}
		jm_append_1__hS(l_stringBuffer, jr_literal(&jls_7bde0028ad95, "Sorry your username and password is invalid on this page."))
		if (jexc != 0) {
			break
		}
		jm_append_1__hS(l_stringBuffer, jr_literal(&jls_c9eb845a41f0, "Trying New login<p>"))
		if (jexc != 0) {
			break
		}
		return jm_toString_0(l_stringBuffer)
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		var l_error int64 = jr_literal(&jls_faf4e3ee7044, "Failed to set role invalid")
		_ = l_error
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_JSPTAGERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(FileAuthenticationTag__uget_logUtil(this), jgetf_EXCEPTION(FileAuthenticationTag__uget_commonStrings(this)), this, jr_literal(&jls_3dfd1dd8341e, "invalidRole()"), l_e)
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
func FileAuthenticationTag__m_isAuthenticationSessionValid_0(this int64) int64 {
	for {
		if jt(jm_getFromString_1__hS(BooleanUtil__s_getInstance_0(), FileAuthenticationTag__uget_authenticated(this))) {
			var l_size int64 = jm_size_0(FileAuthenticationTag__uget_roles(this))
			_ = l_size
			if (jexc != 0) {
				break
			}
			{
				var l_index int64 = 0
				_ = l_index
				var jfirst_N76196 bool = true
				_ = jfirst_N76196
				for {
					if (!jfirst_N76196) {
						l_index = ji((l_index + 1))
					}
					jfirst_N76196 = false
					if (!jt(jb((l_index < l_size)))) {
						break
					}
					var l_mustBeOfRole int64 = jm_get_1__hI(FileAuthenticationTag__uget_roles(this), l_index)
					_ = l_mustBeOfRole
					if (jexc != 0) {
						break
					}
					if jt(jb((jt(jb((FileAuthenticationTag__uget_sessionUserName(this) != 0))) && jt(jm_equals_1__hO(FileAuthenticationTag__uget_role(this), l_mustBeOfRole))))) {
						return jm_booleanValue_0(1)
					}
				}
			}
			if (jexc != 0) {
				break
			}
			return jm_booleanValue_0(0)
		}
		return jm_booleanValue_0(0)
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_JSPTAGERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(FileAuthenticationTag__uget_logUtil(this), jgetf_EXCEPTION(FileAuthenticationTag__uget_commonStrings(this)), this, jr_literal(&jls_c2d0ce27f342, "isAuthenticationSessionValid()"), l_e)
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
func FileAuthenticationTag__m_processIfNewLogin_0(this int64) int64 {
	for {
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_TAGHELPERERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(FileAuthenticationTag__uget_logUtil(this), jr_concat(jr_concat(jr_concat(jr_literal(&jls_3dfc358ad745, "Starting for User: "), FileAuthenticationTag__uget_userName(this)), jr_literal(&jls_623401e28529, " Attempt: ")), jr_strOf(jm_getAttempts_0(FileAuthenticationTag__uget_weblisketSession(this)))), this, jr_literal(&jls_479303e82260, "processIfNewLogin()"))
			if (jexc != 0) {
				break
			}
		}
		if jt(jb((jt(jb((jt(jb((jt(jb((FileAuthenticationTag__uget_userName(this) != 0))) && jt(jb((jm_compareTo_1__hS(FileAuthenticationTag__uget_userName(this), jgetf_EMPTY_STRING(StringUtil__s_getInstance_0())) != 0)))))) && jt(jb((FileAuthenticationTag__uget_password(this) != 0)))))) && jt(jb((jm_compareTo_1__hS(FileAuthenticationTag__uget_password(this), jgetf_EMPTY_STRING(StringUtil__s_getInstance_0())) != 0)))))) {
			var l_login int64 = 0
			_ = l_login
			var l_installerInfo int64 = InstallerInfo__new_0()
			_ = l_installerInfo
			if (jexc != 0) {
				break
			}
			if jt(jm_isValid_2__hSS(l_installerInfo, FileAuthenticationTag__uget_userName(this), FileAuthenticationTag__uget_password(this))) {
				l_login = GLOBALS2__sget_LOGINSUCCESS()
			} else {
				l_login = GLOBALS2__sget_LOGINFAILED()
			}
			if jt(jb((jm_compareTo_1__hS(l_login, GLOBALS2__sget_LOGINSUCCESS()) == 0))) {
				jm_setAttempts_1__hO(FileAuthenticationTag__uget_weblisketSession(this), Integer__new_1(0))
				if (jexc != 0) {
					break
				}
				return jm_booleanValue_0(1)
			}
			jm_nextAttempt_0(this)
			if (jexc != 0) {
				break
			}
			return jm_booleanValue_0(0)
		}
		jm_nextAttempt_0(this)
		if (jexc != 0) {
			break
		}
		return jm_booleanValue_0(0)
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_JSPTAGERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(FileAuthenticationTag__uget_logUtil(this), jgetf_EXCEPTION(FileAuthenticationTag__uget_commonStrings(this)), this, jr_literal(&jls_479303e82260, "processIfNewLogin()"), l_e)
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
func FileAuthenticationTag__m_processInvalidation_0(this int64) int64 {
	for {
		if jt(jm_getFromString_1__hS(BooleanUtil__s_getInstance_0(), FileAuthenticationTag__uget_timeout(this))) {
			jm_invalidateSession_0(this)
			if (jexc != 0) {
				break
			}
			return jm_booleanValue_0(1)
		}
		{
			jm_setTimeout_1__hS(FileAuthenticationTag__uget_weblisketSession(this), jgetf_TRUE_STRING(BooleanFactory__s_getInstance_0()))
			if (jexc != 0) {
				break
			}
			return jm_booleanValue_0(0)
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_JSPTAGERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(FileAuthenticationTag__uget_logUtil(this), jgetf_EXCEPTION(FileAuthenticationTag__uget_commonStrings(this)), this, jr_literal(&jls_c1fbb4f90f88, "isSetToInvalidate()"), l_e)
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
func FileAuthenticationTag__m_doStartTag_0(this int64) int64 {
	for {
		var l_stringUtil int64 = StringUtil__s_getInstance_0()
		_ = l_stringUtil
		if (jexc != 0) {
			break
		}
		FileAuthenticationTag__uset_request(this, jm_getRequest_0(FileAuthenticationTag__uget_pageContext(this)))
		if (jexc != 0) {
			break
		}
		FileAuthenticationTag__uset_weblisketSession(this, BasicWeblisketSession__new_1(FileAuthenticationTag__uget_pageContext(this)))
		if (jexc != 0) {
			break
		}
		jm_getFormData_0(this)
		if (jexc != 0) {
			break
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_JSPTAG(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(FileAuthenticationTag__uget_logUtil(this), jr_literal(&jls_7e9619474ebf, "Started"), this, jgetf_DO_START_TAG(FileAuthenticationTag__uget_tagStrings(this)))
			if (jexc != 0) {
				break
			}
		}
		if jt(jb((FileAuthenticationTag__uget_command(this) != 0))) {
			if jt(jb((jm_compareTo_1__hS(FileAuthenticationTag__uget_command(this), GLOBALS2__sget_CHANGEPASSWORD()) == 0))) {
				if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_JSPTAG(LogConfigTypeFactory__s_getInstance_0()))) {
					jm_putF_3__hSOS(FileAuthenticationTag__uget_logUtil(this), jr_literal(&jls_78f28a6605f4, "Change Password"), this, jgetf_DO_START_TAG(FileAuthenticationTag__uget_tagStrings(this)))
					if (jexc != 0) {
						break
					}
				}
				if jt(jnot(jm_changePassword_0(this))) {
					jm_print_1__hS(jm_getOut_0(FileAuthenticationTag__uget_pageContext(this)), jr_literal(&jls_58a8332bf215, "Password Change Attempt Failed.<p>"))
					if (jexc != 0) {
						break
					}
					return FileAuthenticationTag__uget_EVAL_BODY_INCLUDE(this)
				} else {
					jm_print_1__hS(jm_getOut_0(FileAuthenticationTag__uget_pageContext(this)), jr_literal(&jls_051420bc3bf1, "Password Changed Successfully.<p>"))
					if (jexc != 0) {
						break
					}
					return FileAuthenticationTag__uget_SKIP_BODY(this)
				}
			} else if jt(jb((jm_compareTo_1__hS(FileAuthenticationTag__uget_command(this), WeblisketSessionData__sget_INVALIDATESESSION()) == 0))) {
				if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_JSPTAG(LogConfigTypeFactory__s_getInstance_0()))) {
					jm_putF_3__hSOS(FileAuthenticationTag__uget_logUtil(this), jr_literal(&jls_93b55b80b365, "INVALIDATESESSION"), this, jgetf_DO_START_TAG(FileAuthenticationTag__uget_tagStrings(this)))
					if (jexc != 0) {
						break
					}
				}
				return jm_invalidateSession_0(this)
			} else {
				if jt(jm_isSessionOld_0(this)) {
					if jt(jm_processInvalidation_0(this)) {
						if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_JSPTAG(LogConfigTypeFactory__s_getInstance_0()))) {
							jm_putF_3__hSOS(FileAuthenticationTag__uget_logUtil(this), jr_literal(&jls_8332c706ed3f, "Processing Invalidation"), this, jgetf_DO_START_TAG(FileAuthenticationTag__uget_tagStrings(this)))
							if (jexc != 0) {
								break
							}
						}
						jm_print_1__hS(jm_getOut_0(FileAuthenticationTag__uget_pageContext(this)), jr_literal(&jls_e858240ad326, "Please login again.<p>"))
						if (jexc != 0) {
							break
						}
						if jt(jb((jm_compareTo_1__hS(FileAuthenticationTag__uget_command(this), GLOBALS2__sget_PROCESSBODYIFAUTHENTICATED()) == 0))) {
							return TagSupport__sget_SKIP_BODY()
						} else {
							return TagSupport__sget_EVAL_BODY_INCLUDE()
						}
					} else {
						if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_JSPTAG(LogConfigTypeFactory__s_getInstance_0()))) {
							jm_putF_3__hSOS(FileAuthenticationTag__uget_logUtil(this), jr_literal(&jls_c658c189d4ed, "Preparing session for invalidation"), this, jgetf_DO_START_TAG(FileAuthenticationTag__uget_tagStrings(this)))
							if (jexc != 0) {
								break
							}
						}
						if jt(jb((jm_compareTo_1__hS(FileAuthenticationTag__uget_command(this), GLOBALS2__sget_PROCESSBODYIFAUTHENTICATED()) == 0))) {
							return TagSupport__sget_SKIP_BODY()
						} else {
							return TagSupport__sget_EVAL_BODY_INCLUDE()
						}
					}
				}
				if jt(jb((jt(jb((jt(jb((jt((jb((jt(jb((FileAuthenticationTag__uget_userName(this) == 0))) || jt(jb((jm_compareTo_1__hS(FileAuthenticationTag__uget_userName(this), jgetf_EMPTY_STRING(l_stringUtil)) == 0))))))) && jt((jb((jt(jb((FileAuthenticationTag__uget_password(this) == 0))) || jt(jb((jm_compareTo_1__hS(FileAuthenticationTag__uget_password(this), jgetf_EMPTY_STRING(l_stringUtil)) == 0)))))))))) && jt(jb((FileAuthenticationTag__uget_roles(this) != 0)))))) && jt(jm_isAuthenticationSessionValid_0(this))))) {
					if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_JSPTAG(LogConfigTypeFactory__s_getInstance_0()))) {
						jm_putF_3__hSOS(FileAuthenticationTag__uget_logUtil(this), jr_literal(&jls_e76f4e6fdd3c, "Authenticated session is valid"), this, jgetf_DO_START_TAG(FileAuthenticationTag__uget_tagStrings(this)))
						if (jexc != 0) {
							break
						}
					}
					if jt(jb((jm_compareTo_1__hS(FileAuthenticationTag__uget_command(this), GLOBALS2__sget_PROCESSBODYIFAUTHENTICATED()) == 0))) {
						return TagSupport__sget_EVAL_BODY_INCLUDE()
					} else {
						return TagSupport__sget_SKIP_BODY()
					}
				}
				if jt(jb((jt(jb((jt(jb((FileAuthenticationTag__uget_userName(this) != 0))) && jt(jb((FileAuthenticationTag__uget_password(this) != 0)))))) && jt(jm_processIfNewLogin_0(this))))) {
					if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_JSPTAG(LogConfigTypeFactory__s_getInstance_0()))) {
						jm_putF_3__hSOS(FileAuthenticationTag__uget_logUtil(this), jr_literal(&jls_adf7cd173611, "Processing new login."), this, jgetf_DO_START_TAG(FileAuthenticationTag__uget_tagStrings(this)))
						if (jexc != 0) {
							break
						}
					}
					if jt(jm_isRoleValid_0(this)) {
						if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_JSPTAG(LogConfigTypeFactory__s_getInstance_0()))) {
							jm_putF_3__hSOS(FileAuthenticationTag__uget_logUtil(this), jr_literal(&jls_8cd6cc344a60, "Role is valid - Processing new login"), this, jgetf_DO_START_TAG(FileAuthenticationTag__uget_tagStrings(this)))
							if (jexc != 0) {
								break
							}
						}
						jm_print_1(jm_getOut_0(FileAuthenticationTag__uget_pageContext(this)), jr_strOf(FileAuthenticationTag__u_validRole_0(this)))
						if (jexc != 0) {
							break
						}
						if jt(jb((jm_compareTo_1__hS(FileAuthenticationTag__uget_command(this), GLOBALS2__sget_PROCESSBODYIFAUTHENTICATED()) == 0))) {
							return FileAuthenticationTag__uget_EVAL_BODY_INCLUDE(this)
						} else {
							return FileAuthenticationTag__uget_SKIP_BODY(this)
						}
					} else {
						if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_JSPTAG(LogConfigTypeFactory__s_getInstance_0()))) {
							jm_putF_3__hSOS(FileAuthenticationTag__uget_logUtil(this), jr_literal(&jls_3c0321fcb84e, "Role is not valid - Processing new login"), this, jgetf_DO_START_TAG(FileAuthenticationTag__uget_tagStrings(this)))
							if (jexc != 0) {
								break
							}
						}
						jm_print_1(jm_getOut_0(FileAuthenticationTag__uget_pageContext(this)), jr_strOf(FileAuthenticationTag__u_invalidRole_0(this)))
						if (jexc != 0) {
							break
						}
						if jt(jb((jm_compareTo_1__hS(FileAuthenticationTag__uget_command(this), GLOBALS2__sget_PROCESSBODYIFAUTHENTICATED()) == 0))) {
							return FileAuthenticationTag__uget_SKIP_BODY(this)
						} else {
							return FileAuthenticationTag__uget_EVAL_BODY_INCLUDE(this)
						}
					}
				} else {
					if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_JSPTAG(LogConfigTypeFactory__s_getInstance_0()))) {
						jm_putF_3__hSOS(FileAuthenticationTag__uget_logUtil(this), jr_literal(&jls_99c100c330c9, "Invalid Login"), this, jgetf_DO_START_TAG(FileAuthenticationTag__uget_tagStrings(this)))
						if (jexc != 0) {
							break
						}
					}
					if jt(jb((jt(jb((jt(jb((jt(jb((FileAuthenticationTag__uget_userName(this) != 0))) && jt(jb((jm_compareTo_1__hS(FileAuthenticationTag__uget_userName(this), jgetf_EMPTY_STRING(StringUtil__s_getInstance_0())) != 0)))))) && jt(jb((FileAuthenticationTag__uget_password(this) != 0)))))) && jt(jb((jm_compareTo_1__hS(FileAuthenticationTag__uget_password(this), jgetf_EMPTY_STRING(StringUtil__s_getInstance_0())) != 0)))))) {
						jm_print_1__hS(jm_getOut_0(FileAuthenticationTag__uget_pageContext(this)), jr_literal(&jls_ded42d9ed4a4, "Sorry your username and/or password is invalid.<p>"))
						if (jexc != 0) {
							break
						}
					}
				}
				if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_JSPTAG(LogConfigTypeFactory__s_getInstance_0()))) {
					var l_stringBuffer int64 = StringMaker__new_0()
					_ = l_stringBuffer
					if (jexc != 0) {
						break
					}
					jm_append_1__hS(l_stringBuffer, jr_literal(&jls_68dc859e9ef3, "Major authentication error - userName: "))
					if (jexc != 0) {
						break
					}
					jm_append_1__hS(l_stringBuffer, FileAuthenticationTag__uget_userName(this))
					if (jexc != 0) {
						break
					}
					jm_append_1__hS(l_stringBuffer, jr_literal(&jls_d95efa92e494, " Password: "))
					if (jexc != 0) {
						break
					}
					jm_append_1__hS(l_stringBuffer, FileAuthenticationTag__uget_password(this))
					if (jexc != 0) {
						break
					}
					jm_append_1__hS(l_stringBuffer, jr_literal(&jls_c566f2c6fa1b, " Command: "))
					if (jexc != 0) {
						break
					}
					jm_append_1__hS(l_stringBuffer, FileAuthenticationTag__uget_command(this))
					if (jexc != 0) {
						break
					}
					jm_putF_3__hSOS(FileAuthenticationTag__uget_logUtil(this), jm_toString_0(l_stringBuffer), this, jgetf_DO_START_TAG(FileAuthenticationTag__uget_tagStrings(this)))
					if (jexc != 0) {
						break
					}
				}
				if jt(jb((jm_compareTo_1__hS(FileAuthenticationTag__uget_command(this), GLOBALS2__sget_PROCESSBODYIFAUTHENTICATED()) == 0))) {
					return TagSupport__sget_SKIP_BODY()
				} else {
					return TagSupport__sget_EVAL_BODY_INCLUDE()
				}
			}
		}
		return FileAuthenticationTag__uget_SKIP_BODY(this)
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_LicensingException))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		AbResponseHandler__s_sendJspTagLicensingRedirect_2__hUU(FileAuthenticationTag__uget_pageContext(this), l_e)
		if (jexc != 0) {
			return 0
		}
		return FileAuthenticationTag__uget_SKIP_BODY(this)
	} else if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		AbResponseHandler__s_sendJspTagRedirect_2__hUU(FileAuthenticationTag__uget_pageContext(this), l_e)
		if (jexc != 0) {
			return 0
		}
		return FileAuthenticationTag__uget_SKIP_BODY(this)
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
var jls_e47c2580a657 int64 = 0
var jls_13d439782d95 int64 = 0
var jls_cc8124250f78 int64 = 0
var jls_0b37d87af13b int64 = 0
var jls_620adcbcf06a int64 = 0
var jls_9644c5071395 int64 = 0
var jls_23bc640838d3 int64 = 0
var jls_88426bae55e4 int64 = 0
var jls_ac07f07fe93a int64 = 0
var jls_c9eb845a41f0 int64 = 0
var jls_ce6bb3305656 int64 = 0
var jls_8bd5183711b0 int64 = 0
var jls_7bde0028ad95 int64 = 0
var jls_faf4e3ee7044 int64 = 0
var jls_3dfd1dd8341e int64 = 0
var jls_c2d0ce27f342 int64 = 0
var jls_3dfc358ad745 int64 = 0
var jls_623401e28529 int64 = 0
var jls_479303e82260 int64 = 0
var jls_c1fbb4f90f88 int64 = 0
var jls_7e9619474ebf int64 = 0
var jls_78f28a6605f4 int64 = 0
var jls_58a8332bf215 int64 = 0
var jls_051420bc3bf1 int64 = 0
var jls_93b55b80b365 int64 = 0
var jls_8332c706ed3f int64 = 0
var jls_e858240ad326 int64 = 0
var jls_c658c189d4ed int64 = 0
var jls_e76f4e6fdd3c int64 = 0
var jls_adf7cd173611 int64 = 0
var jls_8cd6cc344a60 int64 = 0
var jls_3c0321fcb84e int64 = 0
var jls_99c100c330c9 int64 = 0
var jls_ded42d9ed4a4 int64 = 0
var jls_68dc859e9ef3 int64 = 0
var jls_d95efa92e494 int64 = 0
var jls_c566f2c6fa1b int64 = 0

