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
// jclass QuoteHelper extends BasicTable
// jfield QuoteHelper logUtil abeClientInformation weblisketSession storeFrontInterface portion
var QuoteHelper__sinit int64 = 0
func QuoteHelper__clinit() int64 {
	if (QuoteHelper__sinit != 0) {
		return 0
	}
	QuoteHelper__sinit = 1
	BasicTable__clinit()
	return 0
	return 0
}
func QuoteHelper__initFields(this int64) int64 {
	QuoteHelper__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	QuoteHelper__uset_abeClientInformation(this, ServiceClientInformationInterfaceFactory__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func QuoteHelper__init_2(this int64, p_hashMap int64, p_pageContext int64) int64 {
	var l_hashMap int64 = p_hashMap
	_ = l_hashMap
	var l_pageContext int64 = p_pageContext
	_ = l_pageContext
	BasicTable__init_0(this)
	if (jexc != 0) {
		return 0
	}
	QuoteHelper__initFields(this)
	var l_storeName int64 = jm_get_1__hS(l_hashMap, jgetf_NAME(StoreFrontData__s_getInstance_0()))
	_ = l_storeName
	if (jexc != 0) {
		return 0
	}
	if jt(jb((l_storeName != 0))) {
		QuoteHelper__uset_storeFrontInterface(this, StoreFrontFactory__s_getInstance_1__hS(l_storeName))
		if (jexc != 0) {
			return 0
		}
	} else {
		QuoteHelper__uset_storeFrontInterface(this, StoreFront__new_0())
		if (jexc != 0) {
			return 0
		}
	}
	QuoteHelper__uset_weblisketSession(this, WeblisketSession__new_2(l_hashMap, l_pageContext))
	if (jexc != 0) {
		return 0
	}
	QuoteHelper__uset_portion(this, Portion__new_1(l_hashMap))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func QuoteHelper__new_2(p_hashMap int64, p_pageContext int64) int64 {
	QuoteHelper__clinit()
	var this int64 = jnew(jcid_QuoteHelper, jsize_QuoteHelper)
	_ = this
	QuoteHelper__init_2(this, p_hashMap, p_pageContext)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func QuoteHelper__m_emailUser_1__pO(this int64, p_quoteRequest int64) int64 {
	var l_quoteRequest int64 = p_quoteRequest
	_ = l_quoteRequest
	var l_user int64 = jm_getUser_1__hS(UserEntityFactory__s_getInstance_0(), jm_getUserName_0(l_quoteRequest))
	_ = l_user
	if (jexc != 0) {
		return 0
	}
	var l_userEmailSubject int64 = jr_literal(&jls_4df73da2b513, "Quote Request Receipt")
	_ = l_userEmailSubject
	var l_stringBuffer int64 = StringMaker__new_0()
	_ = l_stringBuffer
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jr_literal(&jls_88d8e01b70c5, "This is just a verification email. "))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jr_literal(&jls_58b35337e9a4, "We usually respond to quote request within 24 hours."))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jr_literal(&jls_8b8c998722c0, "\x0a\x0aThank You For Your Business."))
	if (jexc != 0) {
		return 0
	}
	var l_userEmailTextBody int64 = jm_toString_0(l_stringBuffer)
	_ = l_userEmailTextBody
	if (jexc != 0) {
		return 0
	}
	var l_basicEmailInfo int64 = StoreEmailInfo__new_3(QuoteHelper__uget_storeFrontInterface(this), l_userEmailSubject, l_userEmailTextBody)
	_ = l_basicEmailInfo
	if (jexc != 0) {
		return 0
	}
	var l_emailInfo int64 = EmailInfo__new_1(l_basicEmailInfo)
	_ = l_emailInfo
	if (jexc != 0) {
		return 0
	}
	var l_userEmailEventHandler int64 = jm_getInstance_3__hOUO(UserEmailEventHandlerSingletons__s_getInstance_0(), QuoteHelper__uget_abeClientInformation(this), UserEmailEventNameData__sget_QUOTEREQUEST(), l_user)
	_ = l_userEmailEventHandler
	if (jexc != 0) {
		return 0
	}
	jm_receiveEmailInfo_2__hUO(l_userEmailEventHandler, UserEmailEventNameData__sget_QUOTEREQUEST(), l_emailInfo)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func QuoteHelper__m_emailAdmins_1__pO(this int64, p_quoteRequest int64) int64 {
	var l_quoteRequest int64 = p_quoteRequest
	_ = l_quoteRequest
	var l_adminEmailSubject int64 = jr_literal(&jls_47f80a510e26, "Quote Request")
	_ = l_adminEmailSubject
	var l_stringBuffer int64 = StringMaker__new_0()
	_ = l_stringBuffer
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jr_literal(&jls_ac0935de63d4, "\x0aUserName: "))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jm_getUserName_0(l_quoteRequest))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jr_literal(&jls_738b83b5d958, "\x0aProject Info: \x0a"))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jm_getProjectInfo_0(l_quoteRequest))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jr_literal(&jls_cc2366b05a77, "\x0aUser Comments: \x0a"))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jm_getUserComments_0(l_quoteRequest))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jr_literal(&jls_1b498c7acfd1, "\x0aBudget: \x0a"))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jm_getBudget_0(l_quoteRequest))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jr_literal(&jls_4d7ffb8b5e9c, "\x0aTime Frame: \x0a"))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jm_getTimeFrame_0(l_quoteRequest))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jr_literal(&jls_a486fbed23a9, "\x0aComments: \x0a"))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jm_getComments_0(l_quoteRequest))
	if (jexc != 0) {
		return 0
	}
	var l_adminEmailTextBody int64 = jm_toString_0(l_stringBuffer)
	_ = l_adminEmailTextBody
	if (jexc != 0) {
		return 0
	}
	var l_basicEmailInfo int64 = StoreEmailInfo__new_3(QuoteHelper__uget_storeFrontInterface(this), l_adminEmailSubject, l_adminEmailTextBody)
	_ = l_basicEmailInfo
	if (jexc != 0) {
		return 0
	}
	var l_emailInfo int64 = EmailInfo__new_1(l_basicEmailInfo)
	_ = l_emailInfo
	if (jexc != 0) {
		return 0
	}
	var l_storeAdminUserEmailEventHandler int64 = jm_getInstance_2__hOU(AdminUserEmailEventHandlerSingletons__s_getInstance_0(), QuoteHelper__uget_abeClientInformation(this), UserEmailEventNameData__sget_QUOTEREQUEST())
	_ = l_storeAdminUserEmailEventHandler
	if (jexc != 0) {
		return 0
	}
	var l_adminUserEmailEventHandler int64 = jm_getInstance_3__hUOO(StoreAdminUserEmailEventHandlerSingletons__s_getInstance_0(), UserEmailEventNameData__sget_QUOTEREQUEST(), QuoteHelper__uget_abeClientInformation(this), QuoteHelper__uget_storeFrontInterface(this))
	_ = l_adminUserEmailEventHandler
	if (jexc != 0) {
		return 0
	}
	jm_receiveEmailInfo_2__hUO(l_storeAdminUserEmailEventHandler, UserEmailEventNameData__sget_QUOTEREQUEST(), l_emailInfo)
	if (jexc != 0) {
		return 0
	}
	jm_receiveEmailInfo_2__hUO(l_adminUserEmailEventHandler, UserEmailEventNameData__sget_QUOTEREQUEST(), l_emailInfo)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func QuoteHelper__m_email_0(this int64) int64 {
	for {
		var l_quoteRequestEntity int64 = jm_getQuoteRequestEntityInstance_0(QuoteRequestEntityFactory__s_getInstance_0())
		_ = l_quoteRequestEntity
		if (jexc != 0) {
			break
		}
		var l_userName int64 = jm_getUserName_0(QuoteHelper__uget_weblisketSession(this))
		_ = l_userName
		if (jexc != 0) {
			break
		}
		var l_vector int64 = jm_getIds_1__hS(l_quoteRequestEntity, l_userName)
		_ = l_vector
		if (jexc != 0) {
			break
		}
		var l_id int64 = 0
		_ = l_id
		var l_size int64 = jm_size_0(l_vector)
		_ = l_size
		if (jexc != 0) {
			break
		}
		{
			var l_index int64 = 0
			_ = l_index
			var jfirst_N79497 bool = true
			_ = jfirst_N79497
			for {
				if (!jfirst_N79497) {
					l_index = ji((l_index + 1))
				}
				jfirst_N79497 = false
				if (!jt(jb((l_index < l_size)))) {
					break
				}
				var l_nextId int64 = jm_intValue_0((jm_get_1__hI(l_vector, l_index)))
				_ = l_nextId
				if (jexc != 0) {
					break
				}
				if jt(jb((l_id < l_nextId))) {
					l_id = l_nextId
				}
			}
		}
		if (jexc != 0) {
			break
		}
		var l_quoteRequest int64 = jm_get_2__hSI(l_quoteRequestEntity, l_userName, l_id)
		_ = l_quoteRequest
		if (jexc != 0) {
			break
		}
		if jt(jb((l_quoteRequest != 0))) {
			jm_emailUser_1__hO(this, l_quoteRequest)
			if (jexc != 0) {
				break
			}
			jm_emailAdmins_1__hO(this, l_quoteRequest)
			if (jexc != 0) {
				break
			}
			return jr_literal(&jls_8ec0554b54eb, "Thank You For Your Business.<p/>")
		} else {
			jthrow(Exception__new_1(jr_literal(&jls_7f0d96858ba9, "No Quote Request")))
			if (jexc != 0) {
				break
			}
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_EMAILLOGGINGERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(QuoteHelper__uget_logUtil(this), jgetf_FAILURE(QuoteHelper__uget_commonStrings(this)), this, jr_literal(&jls_3c3c72fe2122, "email"), l_e)
			if (jexc != 0) {
				return 0
			}
		}
		return jr_literal(&jls_94e24f94b184, "Thank You For Your Business.<p>")
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func QuoteHelper__m_drop_0(this int64) int64 {
	for {
		var l_success int64 = jm_dropTable_0(jm_getQuoteRequestEntityInstance_0(QuoteRequestEntityFactory__s_getInstance_0()))
		_ = l_success
		if (jexc != 0) {
			break
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGS(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(QuoteHelper__uget_logUtil(this), l_success, this, jgetf_DROP(QuoteHelper__uget_commonStrings(this)))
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
		var l_error int64 = jr_literal(&jls_4e270871a477, "Failed to drop QuoteRequest table")
		_ = l_error
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGSERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hUOSU(QuoteHelper__uget_logUtil(this), jgetf_EXCEPTION(QuoteHelper__uget_commonStrings(this)), this, jgetf_DROP(QuoteHelper__uget_commonStrings(this)), l_e)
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
func QuoteHelper__m_create_0(this int64) int64 {
	for {
		var l_success int64 = jm_createTable_0(jm_getQuoteRequestEntityInstance_0(QuoteRequestEntityFactory__s_getInstance_0()))
		_ = l_success
		if (jexc != 0) {
			break
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGS(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(QuoteHelper__uget_logUtil(this), l_success, this, jr_literal(&jls_b1bea21ead14, "create()"))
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
		var l_error int64 = jr_literal(&jls_1b3bd4c65875, "Failed to create new QuoteRequest table")
		_ = l_error
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGSERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hUOSU(QuoteHelper__uget_logUtil(this), jgetf_EXCEPTION(QuoteHelper__uget_commonStrings(this)), this, jr_literal(&jls_b1bea21ead14, "create()"), l_e)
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
func QuoteHelper__m_restore_0(this int64) int64 {
	for {
		var l_success int64 = jr_literal(&jls_f06c9e679dc5, "Restore Successful")
		_ = l_success
		var l_result int64 = jm_restoreTable_2__hUO(AbSqlTableUtil__s_getInstance_0(), jm_getQuoteRequestEntityInstance_0(QuoteRequestEntityFactory__s_getInstance_0()), QuoteHelper__uget_portion(this))
		_ = l_result
		if (jexc != 0) {
			break
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGS(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(QuoteHelper__uget_logUtil(this), l_success, this, jr_literal(&jls_9142d597c9f0, "restore()"))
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
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGSERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hUOSU(QuoteHelper__uget_logUtil(this), jgetf_EXCEPTION(QuoteHelper__uget_commonStrings(this)), this, jr_literal(&jls_9142d597c9f0, "restore()"), l_e)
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
func QuoteHelper__m_backup_0(this int64) int64 {
	for {
		var l_success int64 = jr_literal(&jls_f06c9e679dc5, "Restore Successful")
		_ = l_success
		var l_result int64 = jm_backupTable_1__hU(AbSqlTableUtil__s_getInstance_0(), jm_getQuoteRequestEntityInstance_0(QuoteRequestEntityFactory__s_getInstance_0()))
		_ = l_result
		if (jexc != 0) {
			break
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGS(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(QuoteHelper__uget_logUtil(this), l_success, this, jr_literal(&jls_7e3f277eb64b, "backup()"))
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
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGSERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hUOSU(QuoteHelper__uget_logUtil(this), jgetf_EXCEPTION(QuoteHelper__uget_commonStrings(this)), this, jr_literal(&jls_7e3f277eb64b, "backup()"), l_e)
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
var jls_4df73da2b513 int64 = 0
var jls_88d8e01b70c5 int64 = 0
var jls_58b35337e9a4 int64 = 0
var jls_8b8c998722c0 int64 = 0
var jls_47f80a510e26 int64 = 0
var jls_ac0935de63d4 int64 = 0
var jls_738b83b5d958 int64 = 0
var jls_cc2366b05a77 int64 = 0
var jls_1b498c7acfd1 int64 = 0
var jls_4d7ffb8b5e9c int64 = 0
var jls_a486fbed23a9 int64 = 0
var jls_8ec0554b54eb int64 = 0
var jls_7f0d96858ba9 int64 = 0
var jls_3c3c72fe2122 int64 = 0
var jls_94e24f94b184 int64 = 0
var jls_4e270871a477 int64 = 0
var jls_b1bea21ead14 int64 = 0
var jls_1b3bd4c65875 int64 = 0
var jls_f06c9e679dc5 int64 = 0
var jls_9142d597c9f0 int64 = 0
var jls_360090edc7b3 int64 = 0
var jls_7e3f277eb64b int64 = 0
var jls_14fb5d966444 int64 = 0

