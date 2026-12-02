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
// jclass StoreFrontsRequestHelper extends ModifyTable
// jfield StoreFrontsRequestHelper logUtil abeClientInformation pageContext request weblisketSession storeName modifyingStoreFrontInterface portion
var StoreFrontsRequestHelper__sinit int64 = 0
func StoreFrontsRequestHelper__clinit() int64 {
	if (StoreFrontsRequestHelper__sinit != 0) {
		return 0
	}
	StoreFrontsRequestHelper__sinit = 1
	ModifyTable__clinit()
	return 0
	return 0
}
func StoreFrontsRequestHelper__initFields(this int64) int64 {
	StoreFrontsRequestHelper__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	StoreFrontsRequestHelper__uset_abeClientInformation(this, ServiceClientInformationInterfaceFactory__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func StoreFrontsRequestHelper__init_2(this int64, p_hashMap int64, p_pageContext int64) int64 {
	var l_hashMap int64 = p_hashMap
	_ = l_hashMap
	var l_pageContext int64 = p_pageContext
	_ = l_pageContext
	ModifyTable__init_0(this)
	if (jexc != 0) {
		return 0
	}
	StoreFrontsRequestHelper__initFields(this)
	StoreFrontsRequestHelper__uset_pageContext(this, l_pageContext)
	StoreFrontsRequestHelper__uset_request(this, jm_getRequest_0(l_pageContext))
	if (jexc != 0) {
		return 0
	}
	StoreFrontsRequestHelper__uset_weblisketSession(this, WeblisketSession__new_2(l_hashMap, l_pageContext))
	if (jexc != 0) {
		return 0
	}
	StoreFrontsRequestHelper__uset_portion(this, Portion__new_1(l_hashMap))
	if (jexc != 0) {
		return 0
	}
	jm_getFormData_0(this)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func StoreFrontsRequestHelper__new_2(p_hashMap int64, p_pageContext int64) int64 {
	StoreFrontsRequestHelper__clinit()
	var this int64 = jnew(jcid_StoreFrontsRequestHelper, jsize_StoreFrontsRequestHelper)
	_ = this
	StoreFrontsRequestHelper__init_2(this, p_hashMap, p_pageContext)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func StoreFrontsRequestHelper__m_getFormData_0(this int64) int64 {
	StoreFrontsRequestHelper__uset_storeName(this, jm_getStoreName_0(StoreFrontsRequestHelper__uget_weblisketSession(this)))
	if (jexc != 0) {
		return 0
	}
	StoreFrontsRequestHelper__uset_modifyingStoreFrontInterface(this, StoreFront__new_1(StoreFrontsRequestHelper__uget_request(this)))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func StoreFrontsRequestHelper__m_update_0(this int64) int64 {
	for {
		var l_success int64 = jr_literal(&jls_c81a0eee5f29, "Updated Successfully")
		_ = l_success
		var l_hashMapData int64 = jm_toHashMap_0(StoreFrontsRequestHelper__uget_modifyingStoreFrontInterface(this))
		_ = l_hashMapData
		if (jexc != 0) {
			break
		}
		jm_update_1__hO(jm_getStoreFrontsEntityInstance_0(StoreFrontsEntityFactory__s_getInstance_0()), l_hashMapData)
		if (jexc != 0) {
			break
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGS(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(StoreFrontsRequestHelper__uget_logUtil(this), l_success, this, jr_literal(&jls_50014ca3a348, "update()"))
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
		var l_error int64 = jr_literal(&jls_7f6694a27cda, "Failed to update storefronts table")
		_ = l_error
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGSERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hUOSU(StoreFrontsRequestHelper__uget_logUtil(this), jgetf_EXCEPTION(StoreFrontsRequestHelper__uget_commonStrings(this)), this, jr_literal(&jls_50014ca3a348, "update()"), l_e)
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
func StoreFrontsRequestHelper__m_sendStoreCreatedEmails_0(this int64) int64 {
	var l_storeManagerEmailSubject int64 = jr_concat(jr_literal(&jls_a4926d15204a, "Store Manager Nofification For Store: "), jm_getName_0(StoreFrontsRequestHelper__uget_modifyingStoreFrontInterface(this)))
	_ = l_storeManagerEmailSubject
	if (jexc != 0) {
		return 0
	}
	var l_adminEmailSubject int64 = jr_concat(jr_literal(&jls_8154f00bf3cd, "Admin Notification For Store: "), jm_getName_0(StoreFrontsRequestHelper__uget_modifyingStoreFrontInterface(this)))
	_ = l_adminEmailSubject
	if (jexc != 0) {
		return 0
	}
	var l_stringBuffer int64 = StringMaker__new_0()
	_ = l_stringBuffer
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jr_literal(&jls_5cbe85fa08d0, "Store Created: "))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jm_getName_0(StoreFrontsRequestHelper__uget_modifyingStoreFrontInterface(this)))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jr_literal(&jls_3d80e077b8c9, "\x0a\x0a"))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jr_literal(&jls_95813a01883d, "Click here for the Admin Interface:\x0a"))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jm_getCurrentHomeHostName_0(StoreFrontsRequestHelper__uget_modifyingStoreFrontInterface(this)))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jr_literal(&jls_e65439f421ae, "/admin/login.jsp\x0a\x0a"))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jr_literal(&jls_9909d1f1bc76, "Goto Your Store:\x0a"))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jm_getCurrentHomeHostName_0(StoreFrontsRequestHelper__uget_modifyingStoreFrontInterface(this)))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jm_getName_0(StoreFrontsRequestHelper__uget_modifyingStoreFrontInterface(this)))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jr_literal(&jls_d5fb1b83c891, "/index.jsp"))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jr_literal(&jls_3d80e077b8c9, "\x0a\x0a"))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jr_literal(&jls_5df3785c10b2, "UserName: "))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jm_getUserName_0(StoreFrontsRequestHelper__uget_weblisketSession(this)))
	if (jexc != 0) {
		return 0
	}
	var l_adminEmailTextBody int64 = jm_toString_0(l_stringBuffer)
	_ = l_adminEmailTextBody
	if (jexc != 0) {
		return 0
	}
	var l_adminBasicEmailInfo int64 = AdminEmailInfo__new_2(l_adminEmailSubject, l_adminEmailTextBody)
	_ = l_adminBasicEmailInfo
	if (jexc != 0) {
		return 0
	}
	var l_storeAdminBasicEmailInfo int64 = StoreEmailInfo__new_3(StoreFrontsRequestHelper__uget_modifyingStoreFrontInterface(this), l_storeManagerEmailSubject, l_adminEmailTextBody)
	_ = l_storeAdminBasicEmailInfo
	if (jexc != 0) {
		return 0
	}
	var l_storeAdminEmailInfo int64 = EmailInfo__new_1(l_storeAdminBasicEmailInfo)
	_ = l_storeAdminEmailInfo
	if (jexc != 0) {
		return 0
	}
	var l_adminEmailInfo int64 = EmailInfo__new_1(l_adminBasicEmailInfo)
	_ = l_adminEmailInfo
	if (jexc != 0) {
		return 0
	}
	var l_adminUserEmailEventHandler int64 = jm_getInstance_2__hOU(AdminUserEmailEventHandlerSingletons__s_getInstance_0(), StoreFrontsRequestHelper__uget_abeClientInformation(this), UserEmailEventNameData__sget_STORECREATED())
	_ = l_adminUserEmailEventHandler
	if (jexc != 0) {
		return 0
	}
	var l_storeAdminUserEmailEventHandler int64 = jm_getInstance_3__hUOO(StoreAdminUserEmailEventHandlerSingletons__s_getInstance_0(), UserEmailEventNameData__sget_STORECREATED(), StoreFrontsRequestHelper__uget_abeClientInformation(this), StoreFrontsRequestHelper__uget_modifyingStoreFrontInterface(this))
	_ = l_storeAdminUserEmailEventHandler
	if (jexc != 0) {
		return 0
	}
	jm_receiveEmailInfo_2__hUO(l_storeAdminUserEmailEventHandler, UserEmailEventNameData__sget_STORECREATED(), l_storeAdminEmailInfo)
	if (jexc != 0) {
		return 0
	}
	jm_receiveEmailInfo_2__hUO(l_adminUserEmailEventHandler, UserEmailEventNameData__sget_STORECREATED(), l_adminEmailInfo)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func StoreFrontsRequestHelper__m_install_0(this int64) int64 {
	for {
		var l_stringBuffer int64 = StringMaker__new_0()
		_ = l_stringBuffer
		if (jexc != 0) {
			break
		}
		jm_append_1__hS(l_stringBuffer, jr_literal(&jls_4ec30f0093d7, "Intall StoreFront Successfully: "))
		if (jexc != 0) {
			break
		}
		jm_appendint_1__hI(l_stringBuffer, jm_intValue_0(jm_getCurrent_0(StoreFrontsRequestHelper__uget_portion(this))))
		if (jexc != 0) {
			break
		}
		jm_append_1__hS(l_stringBuffer, jr_literal(&jls_8702d0638bb5, " of "))
		if (jexc != 0) {
			break
		}
		jm_appendint_1__hI(l_stringBuffer, jm_intValue_0(jm_getTotal_0(StoreFrontsRequestHelper__uget_portion(this))))
		if (jexc != 0) {
			break
		}
		var l_success int64 = jm_toString_0(l_stringBuffer)
		_ = l_success
		if (jexc != 0) {
			break
		}
		jm_install_2__hII(StoreFrontsRequestHelper__uget_modifyingStoreFrontInterface(this), jm_intValue_0(jm_getCurrent_0(StoreFrontsRequestHelper__uget_portion(this))), jm_intValue_0(jm_getTotal_0(StoreFrontsRequestHelper__uget_portion(this))))
		if (jexc != 0) {
			break
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGS(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(StoreFrontsRequestHelper__uget_logUtil(this), l_success, this, jr_literal(&jls_ee3aa6cba9e3, "install()"))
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
		var l_error int64 = jr_literal(&jls_5ab66b72ad69, "Failed to Install storefront")
		_ = l_error
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGSERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hUOSU(StoreFrontsRequestHelper__uget_logUtil(this), jgetf_EXCEPTION(StoreFrontsRequestHelper__uget_commonStrings(this)), this, jr_literal(&jls_ee3aa6cba9e3, "install()"), l_e)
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
func StoreFrontsRequestHelper__m_insert_0(this int64) int64 {
	for {
		var l_success int64 = jr_literal(&jls_51a9f2371e94, "Added Successfully")
		_ = l_success
		var l_values int64 = jm_toVector_0(StoreFrontsRequestHelper__uget_modifyingStoreFrontInterface(this))
		_ = l_values
		if (jexc != 0) {
			break
		}
		jm_insert_1__hO(jm_getStoreFrontsEntityInstance_0(StoreFrontsEntityFactory__s_getInstance_0()), l_values)
		if (jexc != 0) {
			break
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGS(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(StoreFrontsRequestHelper__uget_logUtil(this), l_success, this, jr_literal(&jls_aa15dcbfb86f, "insert()"))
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
		var l_error int64 = jr_literal(&jls_542e630636d0, "Failed to add storefront")
		_ = l_error
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGSERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hUOSU(StoreFrontsRequestHelper__uget_logUtil(this), jgetf_EXCEPTION(StoreFrontsRequestHelper__uget_commonStrings(this)), this, jr_literal(&jls_aa15dcbfb86f, "insert()"), l_e)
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
func StoreFrontsRequestHelper__m_delete_0(this int64) int64 {
	for {
		var l_success int64 = jr_literal(&jls_8781f96c7ae9, "Delete Successfully")
		_ = l_success
		jm_delete_1__hS(jm_getStoreFrontsEntityInstance_0(StoreFrontsEntityFactory__s_getInstance_0()), StoreFrontsRequestHelper__uget_storeName(this))
		if (jexc != 0) {
			break
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGS(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(StoreFrontsRequestHelper__uget_logUtil(this), l_success, this, jr_literal(&jls_096090baca91, "delete()"))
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
		var l_error int64 = jr_literal(&jls_2baadc2050e0, "Failed to delete storefronts table")
		_ = l_error
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGSERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hUOSU(StoreFrontsRequestHelper__uget_logUtil(this), jgetf_EXCEPTION(StoreFrontsRequestHelper__uget_commonStrings(this)), this, jr_literal(&jls_096090baca91, "delete()"), l_e)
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
var jls_c81a0eee5f29 int64 = 0
var jls_50014ca3a348 int64 = 0
var jls_7f6694a27cda int64 = 0
var jls_a4926d15204a int64 = 0
var jls_8154f00bf3cd int64 = 0
var jls_5cbe85fa08d0 int64 = 0
var jls_3d80e077b8c9 int64 = 0
var jls_95813a01883d int64 = 0
var jls_e65439f421ae int64 = 0
var jls_9909d1f1bc76 int64 = 0
var jls_d5fb1b83c891 int64 = 0
var jls_5df3785c10b2 int64 = 0
var jls_4ec30f0093d7 int64 = 0
var jls_8702d0638bb5 int64 = 0
var jls_ee3aa6cba9e3 int64 = 0
var jls_5ab66b72ad69 int64 = 0
var jls_51a9f2371e94 int64 = 0
var jls_aa15dcbfb86f int64 = 0
var jls_542e630636d0 int64 = 0
var jls_8781f96c7ae9 int64 = 0
var jls_096090baca91 int64 = 0
var jls_2baadc2050e0 int64 = 0

