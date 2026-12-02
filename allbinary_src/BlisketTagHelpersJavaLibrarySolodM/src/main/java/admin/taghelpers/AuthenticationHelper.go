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
// jclass AuthenticationHelper extends TagHelper
// jfield AuthenticationHelper logUtil weblisketSession authenticated sessionUserName role timeout attemptsInteger
var AuthenticationHelper__sinit int64 = 0
func AuthenticationHelper__clinit() int64 {
	if (AuthenticationHelper__sinit != 0) {
		return 0
	}
	AuthenticationHelper__sinit = 1
	TagHelper__clinit()
	return 0
	return 0
}
func AuthenticationHelper__initFields(this int64) int64 {
	AuthenticationHelper__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func AuthenticationHelper__init_2(this int64, p_hashMap int64, p_pageContext int64) int64 {
	var l_hashMap int64 = p_hashMap
	_ = l_hashMap
	var l_pageContext int64 = p_pageContext
	_ = l_pageContext
	AuthenticationHelper__init_b_2(this, l_hashMap, jm_getRequest_0(l_pageContext))
	return 0
	return 0
}
func AuthenticationHelper__new_2(p_hashMap int64, p_pageContext int64) int64 {
	AuthenticationHelper__clinit()
	var this int64 = jnew(jcid_AuthenticationHelper, jsize_AuthenticationHelper)
	_ = this
	AuthenticationHelper__init_2(this, p_hashMap, p_pageContext)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func AuthenticationHelper__init_b_2(this int64, p_hashMap int64, p_httpServletRequest int64) int64 {
	var l_hashMap int64 = p_hashMap
	_ = l_hashMap
	var l_httpServletRequest int64 = p_httpServletRequest
	_ = l_httpServletRequest
	TagHelper__init_0(this)
	if (jexc != 0) {
		return 0
	}
	AuthenticationHelper__initFields(this)
	AuthenticationHelper__uset_weblisketSession(this, WeblisketSession__new_2(l_hashMap, l_httpServletRequest))
	if (jexc != 0) {
		return 0
	}
	jm_getFormData_0(this)
	if (jexc != 0) {
		return 0
	}
	if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_AUTHENTICATION(LogConfigTypeFactory__s_getInstance_0()))) {
		jm_putF_3__hOOS(AuthenticationHelper__uget_logUtil(this), jm_outputSessionInfo_0(this), this, jgetf_CONSTRUCTOR(AuthenticationHelper__uget_commonStrings(this)))
		if (jexc != 0) {
			return 0
		}
	}
	return 0
	return 0
}
func AuthenticationHelper__new_b_2(p_hashMap int64, p_httpServletRequest int64) int64 {
	AuthenticationHelper__clinit()
	var this int64 = jnew(jcid_AuthenticationHelper, jsize_AuthenticationHelper)
	_ = this
	AuthenticationHelper__init_b_2(this, p_hashMap, p_httpServletRequest)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func AuthenticationHelper__m_getFormData_0(this int64) int64 {
	AuthenticationHelper__uset_authenticated(this, jm_getAuthentication_0(AuthenticationHelper__uget_weblisketSession(this)))
	if (jexc != 0) {
		return 0
	}
	AuthenticationHelper__uset_sessionUserName(this, jm_getUserName_0(AuthenticationHelper__uget_weblisketSession(this)))
	if (jexc != 0) {
		return 0
	}
	AuthenticationHelper__uset_role(this, jm_getRole_0(AuthenticationHelper__uget_weblisketSession(this)))
	if (jexc != 0) {
		return 0
	}
	AuthenticationHelper__uset_attemptsInteger(this, jm_getAttempts_0(AuthenticationHelper__uget_weblisketSession(this)))
	if (jexc != 0) {
		return 0
	}
	AuthenticationHelper__uset_timeout(this, jm_getTimeout_0(AuthenticationHelper__uget_weblisketSession(this)))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func AuthenticationHelper__m_invalidateSession_0(this int64) int64 {
	for {
		jm_clear_0(AuthenticationHelper__uget_weblisketSession(this))
		if (jexc != 0) {
			break
		}
		return Integer__new_1(TagSupport__sget_EVAL_BODY_INCLUDE())
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_AUTHENTICATIONERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(AuthenticationHelper__uget_logUtil(this), jgetf_EXCEPTION(AuthenticationHelper__uget_commonStrings(this)), this, jr_literal(&jls_e47c2580a657, "invalidateSession()"), l_e)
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
func AuthenticationHelper__m_isSessionOld_0(this int64) int64 {
	if jt(jb((AuthenticationHelper__uget_role(this) != 0))) {
		var l_timeCreated int64 = jm_getCreationTime_0(AuthenticationHelper__uget_weblisketSession(this))
		_ = l_timeCreated
		if (jexc != 0) {
			return 0
		}
		var l_sessionTimout int64 = jm_getSessionTimeout_0(AuthenticationHelper__uget_role(this))
		_ = l_sessionTimout
		if (jexc != 0) {
			return 0
		}
		var l_calendar int64 = Calendar__s_getInstance_0()
		_ = l_calendar
		if (jexc != 0) {
			return 0
		}
		var l_timeFirst int64 = jlsub(jm_getTimeInMillis_0(l_calendar), l_sessionTimout)
		_ = l_timeFirst
		if (jexc != 0) {
			return 0
		}
		if jt(jb((l_timeFirst > l_timeCreated))) {
			if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_AUTHENTICATION(LogConfigTypeFactory__s_getInstance_0()))) {
				var l_stringBuffer int64 = StringMaker__new_0()
				_ = l_stringBuffer
				if (jexc != 0) {
					return 0
				}
				jm_append_1__hS(l_stringBuffer, jr_literal(&jls_13d439782d95, "Session Is Old - Timeout: "))
				if (jexc != 0) {
					return 0
				}
				jm_appendlong_1__hL(l_stringBuffer, l_sessionTimout)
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
				jm_appendlong_1__hL(l_stringBuffer, l_timeCreated)
				if (jexc != 0) {
					return 0
				}
				jm_putF_3__hSOS(AuthenticationHelper__uget_logUtil(this), jm_toString_0(l_stringBuffer), this, jr_literal(&jls_620adcbcf06a, "isSessionOld()"))
				if (jexc != 0) {
					return 0
				}
			}
			return 1
		}
	} else {
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_AUTHENTICATION(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(AuthenticationHelper__uget_logUtil(this), jr_literal(&jls_9644c5071395, "Role Is Not In Session"), this, jr_literal(&jls_620adcbcf06a, "isSessionOld()"))
			if (jexc != 0) {
				return 0
			}
		}
	}
	return jm_isRarelyUsedSession_0(this)
	return 0
	return 0
}
func AuthenticationHelper__m_isRarelyUsedSession_0(this int64) int64 {
	if jt(jb((AuthenticationHelper__uget_role(this) != 0))) {
		var l_timeCreated int64 = jm_getCreationTime_0(AuthenticationHelper__uget_weblisketSession(this))
		_ = l_timeCreated
		if (jexc != 0) {
			return 0
		}
		var l_lastAccess int64 = jm_getLastAccessedTime_0(AuthenticationHelper__uget_weblisketSession(this))
		_ = l_lastAccess
		if (jexc != 0) {
			return 0
		}
		var l_inactivityAllowed int64 = jm_getSessionInactivityTimeout_0(AuthenticationHelper__uget_role(this))
		_ = l_inactivityAllowed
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
			jm_appendlong_1__hL(l_stringBuffer, l_inactivityAllowed)
			if (jexc != 0) {
				return 0
			}
			jm_putF_3__hSOS(AuthenticationHelper__uget_logUtil(this), jm_toString_0(l_stringBuffer), this, jr_literal(&jls_88426bae55e4, "isRarelyUsedSession()"))
			if (jexc != 0) {
				return 0
			}
		}
	} else {
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_AUTHENTICATION(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(AuthenticationHelper__uget_logUtil(this), jr_literal(&jls_9644c5071395, "Role Is Not In Session"), this, jr_literal(&jls_88426bae55e4, "isRarelyUsedSession()"))
			if (jexc != 0) {
				return 0
			}
		}
	}
	return 0
	return 0
	return 0
}
func AuthenticationHelper__m_validRole_0(this int64) int64 {
	for {
		var l_stringBuffer int64 = StringMaker__new_0()
		_ = l_stringBuffer
		if (jexc != 0) {
			break
		}
		jm_append_1__hS(l_stringBuffer, jr_literal(&jls_6fe8cba27c23, "Trying New login<p/>"))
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
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_AUTHENTICATIONERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(AuthenticationHelper__uget_logUtil(this), jgetf_EXCEPTION(AuthenticationHelper__uget_commonStrings(this)), this, jr_literal(&jls_8bd5183711b0, "validRole()"), l_e)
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
func AuthenticationHelper__m_invalidRole_0(this int64) int64 {
	for {
		jm_setAuthenticated_1__hZ(AuthenticationHelper__uget_weblisketSession(this), 0)
		if (jexc != 0) {
			break
		}
		var l_stringBuffer int64 = StringMaker__new_0()
		_ = l_stringBuffer
		if (jexc != 0) {
			break
		}
		jm_append_1__hS(l_stringBuffer, jr_literal(&jls_9bb5bea96b40, "Sorry your username and password is invalid on this page. "))
		if (jexc != 0) {
			break
		}
		jm_append_1__hS(l_stringBuffer, jr_literal(&jls_6fe8cba27c23, "Trying New login<p/>"))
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
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_AUTHENTICATIONERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(AuthenticationHelper__uget_logUtil(this), jgetf_EXCEPTION(AuthenticationHelper__uget_commonStrings(this)), this, jr_literal(&jls_3dfd1dd8341e, "invalidRole()"), l_e)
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
func AuthenticationHelper__m_isAuthenticated_0(this int64) int64 {
	if jt(jm_getFromString_1__hS(BooleanUtil__s_getInstance_0(), AuthenticationHelper__uget_authenticated(this))) {
		return 1
	} else {
		return 0
	}
	return 0
	return 0
}
func AuthenticationHelper__m_isAuthenticationSessionValid_1__pO(this int64, p_roles int64) int64 {
	var l_roles int64 = p_roles
	_ = l_roles
	for {
		if jt(jb((AuthenticationHelper__uget_role(this) != 0))) {
			if jt(jm_isAuthenticated_0(this)) {
				if jt(jb((AuthenticationHelper__uget_sessionUserName(this) != 0))) {
					var l_basicUserRole int64 = jm_getBasicUserRole_0(AuthenticationHelper__uget_role(this))
					_ = l_basicUserRole
					if (jexc != 0) {
						break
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
						var jfirst_N76171 bool = true
						_ = jfirst_N76171
						for {
							if (!jfirst_N76171) {
								l_index = ji((l_index + 1))
							}
							jfirst_N76171 = false
							if (!jt(jb((l_index < l_size)))) {
								break
							}
							var l_mustBeOfRole int64 = jr_aget(l_basicUserRoleArray, l_index)
							_ = l_mustBeOfRole
							if (jexc != 0) {
								break
							}
							if jt(jm_equals_1__hO(l_basicUserRole, l_mustBeOfRole)) {
								if jt(jm_equals_1__hU(l_basicUserRole, jgetf_CUSTOMER(UserRoleFactory__s_getInstance_0()))) {
									var l_userEntityInterface int64 = UserEntityFactory__s_getInstance_0()
									_ = l_userEntityInterface
									if (jexc != 0) {
										break
									}
									var l_userInterface int64 = jm_getUser_1__hS(l_userEntityInterface, AuthenticationHelper__uget_sessionUserName(this))
									_ = l_userInterface
									if (jexc != 0) {
										break
									}
									if jt(jnot(jm_booleanValue_0(jm_isSessionValid_0(l_userInterface)))) {
										return 0
									}
								}
								return 1
							}
						}
					}
					if (jexc != 0) {
						break
					}
				}
				return 0
			}
		} else {
			if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_AUTHENTICATION(LogConfigTypeFactory__s_getInstance_0()))) {
				jm_putF_3__hSOS(AuthenticationHelper__uget_logUtil(this), jr_literal(&jls_9644c5071395, "Role Is Not In Session"), this, jr_literal(&jls_c2d0ce27f342, "isAuthenticationSessionValid()"))
				if (jexc != 0) {
					break
				}
			}
		}
		return 0
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_AUTHENTICATIONERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(AuthenticationHelper__uget_logUtil(this), jgetf_EXCEPTION(AuthenticationHelper__uget_commonStrings(this)), this, jr_literal(&jls_2849f8a1833d, "isAuthenticatedSessionValid()"), l_e)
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
func AuthenticationHelper__m_nextAttempt_0(this int64) int64 {
	if jt(jb((jt(jb((AuthenticationHelper__uget_attemptsInteger(this) != 0))) && jt(jb((jm_intValue_0(AuthenticationHelper__uget_attemptsInteger(this)) > 0)))))) {
		jm_setAttempts_1__hO(AuthenticationHelper__uget_weblisketSession(this), Integer__new_1(ji((jm_intValue_0(AuthenticationHelper__uget_attemptsInteger(this)) + 1))))
		if (jexc != 0) {
			return 0
		}
	} else {
		jm_setAttempts_1__hO(AuthenticationHelper__uget_weblisketSession(this), Integer__new_1(1))
		if (jexc != 0) {
			return 0
		}
	}
	return 0
	return 0
}
func AuthenticationHelper__m_processIfNewLogin_2__pSS(this int64, p_userName int64, p_password int64) int64 {
	var l_userName int64 = p_userName
	_ = l_userName
	var l_password int64 = p_password
	_ = l_password
	for {
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_AUTHENTICATIONERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(AuthenticationHelper__uget_logUtil(this), jr_concat(jr_literal(&jls_8005d84db4c7, "Starting: "), l_userName), this, jr_literal(&jls_479303e82260, "processIfNewLogin()"))
			if (jexc != 0) {
				break
			}
		}
		if jt(jb((jt(jb((jt(jb((jt(jb((l_userName != 0))) && jt(jb((jm_compareTo_1__hS(l_userName, jgetf_EMPTY_STRING(StringUtil__s_getInstance_0())) != 0)))))) && jt(jb((l_password != 0)))))) && jt(jb((jm_compareTo_1__hS(l_password, jgetf_EMPTY_STRING(StringUtil__s_getInstance_0())) != 0)))))) {
			var l_login int64 = 0
			_ = l_login
			var l_userEntityInterface int64 = UserEntityFactory__s_getInstance_0()
			_ = l_userEntityInterface
			if (jexc != 0) {
				break
			}
			l_login = jm_login_2__hSS(l_userEntityInterface, l_userName, l_password)
			if (jexc != 0) {
				break
			}
			if jt(jb((jm_compareTo_1__hS(l_login, GLOBALS2__sget_LOGINSUCCESS()) == 0))) {
				var l_userInterface int64 = jm_getUser_1__hS(l_userEntityInterface, l_userName)
				_ = l_userInterface
				if (jexc != 0) {
					break
				}
				if jt(jm_booleanValue_0(jm_isSessionValid_0(l_userInterface))) {
					jm_setAttempts_1__hO(AuthenticationHelper__uget_weblisketSession(this), Integer__new_1(0))
					if (jexc != 0) {
						break
					}
					return 1
				}
			}
			jm_nextAttempt_0(this)
			if (jexc != 0) {
				break
			}
			return 0
		}
		jm_nextAttempt_0(this)
		if (jexc != 0) {
			break
		}
		return 0
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_AUTHENTICATIONERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(AuthenticationHelper__uget_logUtil(this), jgetf_EXCEPTION(AuthenticationHelper__uget_commonStrings(this)), this, jr_literal(&jls_479303e82260, "processIfNewLogin()"), l_e)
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
func AuthenticationHelper__m_processInvalidation_0(this int64) int64 {
	for {
		if jt(jm_getFromString_1__hS(BooleanUtil__s_getInstance_0(), AuthenticationHelper__uget_timeout(this))) {
			jm_invalidateSession_0(this)
			if (jexc != 0) {
				break
			}
			return 1
		}
		{
			jm_setTimeout_1__hS(AuthenticationHelper__uget_weblisketSession(this), jgetf_TRUE_STRING(BooleanFactory__s_getInstance_0()))
			if (jexc != 0) {
				break
			}
			return 0
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_AUTHENTICATIONERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(AuthenticationHelper__uget_logUtil(this), jgetf_EXCEPTION(AuthenticationHelper__uget_commonStrings(this)), this, jr_literal(&jls_1d4923a3524d, "processInvalidation()"), l_e)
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
func AuthenticationHelper__m_outputSessionInfo_0(this int64) int64 {
	for {
		var l_calendar int64 = Calendar__s_getInstance_0()
		_ = l_calendar
		if (jexc != 0) {
			break
		}
		var l_timeCreated int64 = jm_getCreationTime_0(AuthenticationHelper__uget_weblisketSession(this))
		_ = l_timeCreated
		if (jexc != 0) {
			break
		}
		var l_stringBuffer int64 = StringMaker__new_0()
		_ = l_stringBuffer
		if (jexc != 0) {
			break
		}
		var l_lastAccess int64 = jm_getLastAccessedTime_0(AuthenticationHelper__uget_weblisketSession(this))
		_ = l_lastAccess
		if (jexc != 0) {
			break
		}
		jm_append_1__hS(l_stringBuffer, jr_concat(jr_concat(jr_literal(&jls_5212ef0a277d, "Time Since Last Access: "), jr_strOfLong((jlsub(jm_getTimeInMillis_0(l_calendar), l_lastAccess)))), jr_literal(&jls_9435194b4909, "<br/>\x0a")))
		if (jexc != 0) {
			break
		}
		if jt(jb((AuthenticationHelper__uget_role(this) != 0))) {
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_fd4e52ce08f8, "Auth: "))
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, AuthenticationHelper__uget_authenticated(this))
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_d208d124ddc0, " UserName: "))
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, AuthenticationHelper__uget_sessionUserName(this))
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_667051eb5ac2, " Role: "))
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, jm_toString_0(AuthenticationHelper__uget_role(this)))
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_9435194b4909, "<br/>\x0a"))
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_6337af46c71d, "Time Left: "))
			if (jexc != 0) {
				break
			}
			jm_appendlong_1__hL(l_stringBuffer, (jlsub(jm_getSessionTimeout_0(AuthenticationHelper__uget_role(this)), (jlsub(jm_getTimeInMillis_0(l_calendar), l_timeCreated)))))
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_9435194b4909, "<br/>\x0a"))
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_d34a47782eef, "Inactivity Time Allowed: "))
			if (jexc != 0) {
				break
			}
			jm_appendlong_1__hL(l_stringBuffer, jm_getSessionTimeout_0(AuthenticationHelper__uget_role(this)))
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_9435194b4909, "<br/>\x0a"))
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_d34a47782eef, "Inactivity Time Allowed: "))
			if (jexc != 0) {
				break
			}
			jm_appendlong_1__hL(l_stringBuffer, jm_getSessionInactivityTimeout_0(AuthenticationHelper__uget_role(this)))
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_9435194b4909, "<br/>\x0a"))
			if (jexc != 0) {
				break
			}
		} else {
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_e242d3fd79ca, "Role Is Not Set<br/>\x0a"))
			if (jexc != 0) {
				break
			}
		}
		return jm_toString_0(l_stringBuffer)
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		return jr_literal(&jls_679348fd6db8, "Error")
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func AuthenticationHelper__m_getRole_0(this int64) int64 {
	return AuthenticationHelper__uget_role(this)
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
var jls_6fe8cba27c23 int64 = 0
var jls_ce6bb3305656 int64 = 0
var jls_8bd5183711b0 int64 = 0
var jls_9bb5bea96b40 int64 = 0
var jls_faf4e3ee7044 int64 = 0
var jls_3dfd1dd8341e int64 = 0
var jls_c2d0ce27f342 int64 = 0
var jls_2849f8a1833d int64 = 0
var jls_8005d84db4c7 int64 = 0
var jls_479303e82260 int64 = 0
var jls_1d4923a3524d int64 = 0
var jls_5212ef0a277d int64 = 0
var jls_9435194b4909 int64 = 0
var jls_fd4e52ce08f8 int64 = 0
var jls_d208d124ddc0 int64 = 0
var jls_667051eb5ac2 int64 = 0
var jls_6337af46c71d int64 = 0
var jls_d34a47782eef int64 = 0
var jls_e242d3fd79ca int64 = 0
var jls_679348fd6db8 int64 = 0

