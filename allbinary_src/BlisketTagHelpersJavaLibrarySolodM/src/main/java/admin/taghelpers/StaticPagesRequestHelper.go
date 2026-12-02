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
// jclass StaticPagesRequestHelper extends AbContext implements TagHelperInterface
// jfield StaticPagesRequestHelper logUtil abeClientInformation request storeName searchParams xslFile
var StaticPagesRequestHelper__sinit int64 = 0
func StaticPagesRequestHelper__clinit() int64 {
	if (StaticPagesRequestHelper__sinit != 0) {
		return 0
	}
	StaticPagesRequestHelper__sinit = 1
	AbContext__clinit()
	return 0
	return 0
}
func StaticPagesRequestHelper__initFields(this int64) int64 {
	StaticPagesRequestHelper__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	StaticPagesRequestHelper__uset_abeClientInformation(this, ServiceClientInformationInterfaceFactory__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func StaticPagesRequestHelper__init_2(this int64, p_propertiesHashMap int64, p_pageContext int64) int64 {
	var l_propertiesHashMap int64 = p_propertiesHashMap
	_ = l_propertiesHashMap
	var l_pageContext int64 = p_pageContext
	_ = l_pageContext
	AbContext__init_2(this, l_propertiesHashMap, l_pageContext)
	if (jexc != 0) {
		return 0
	}
	StaticPagesRequestHelper__initFields(this)
	StaticPagesRequestHelper__uset_request(this, jm_getRequest_0(l_pageContext))
	if (jexc != 0) {
		return 0
	}
	StaticPagesRequestHelper__uset_xslFile(this, jm_get_1__hS(l_propertiesHashMap, jgetf_TEMPLATEFILENAME(TransformInfoData__s_getInstance_0())))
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
func StaticPagesRequestHelper__new_2(p_propertiesHashMap int64, p_pageContext int64) int64 {
	StaticPagesRequestHelper__clinit()
	var this int64 = jnew(jcid_StaticPagesRequestHelper, jsize_StaticPagesRequestHelper)
	_ = this
	StaticPagesRequestHelper__init_2(this, p_propertiesHashMap, p_pageContext)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func StaticPagesRequestHelper__m_getFormData_0(this int64) int64 {
	StaticPagesRequestHelper__uset_storeName(this, jm_getParameter_1__hS(StaticPagesRequestHelper__uget_request(this), jgetf_NAME(StoreFrontData__s_getInstance_0())))
	if (jexc != 0) {
		return 0
	}
	StaticPagesRequestHelper__uset_searchParams(this, SearchParams__new_1(StaticPagesRequestHelper__uget_request(this)))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func StaticPagesRequestHelper__m_email_0(this int64) int64 {
	for {
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_EMAILLOGGING(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(StaticPagesRequestHelper__uget_logUtil(this), jr_literal(&jls_bb19811ba7c0, "Generated Static Pages Notification Email"), this, jr_literal(&jls_3c3c72fe2122, "email"))
			if (jexc != 0) {
				break
			}
		}
		var l_storeFrontInterface int64 = StoreFrontFactory__s_getInstance_1__hS(StaticPagesRequestHelper__uget_storeName(this))
		_ = l_storeFrontInterface
		if (jexc != 0) {
			break
		}
		var l_adminEmailSubject int64 = jr_literal(&jls_f8d103050d56, "Generated Static Pages Email Notification")
		_ = l_adminEmailSubject
		var l_adminEmailTextBody int64 = jr_concat(jr_literal(&jls_7c7b56046060, "Generated static pages for store: "), StaticPagesRequestHelper__uget_storeName(this))
		_ = l_adminEmailTextBody
		var l_adminBasicEmailInfo int64 = AdminEmailInfo__new_2(l_adminEmailSubject, l_adminEmailTextBody)
		_ = l_adminBasicEmailInfo
		if (jexc != 0) {
			break
		}
		var l_storeAdminBasicEmailInfo int64 = StoreEmailInfo__new_3(l_storeFrontInterface, l_adminEmailSubject, l_adminEmailTextBody)
		_ = l_storeAdminBasicEmailInfo
		if (jexc != 0) {
			break
		}
		var l_storeAdminEmailInfo int64 = EmailInfo__new_1(l_storeAdminBasicEmailInfo)
		_ = l_storeAdminEmailInfo
		if (jexc != 0) {
			break
		}
		var l_adminEmailInfo int64 = EmailInfo__new_1(l_adminBasicEmailInfo)
		_ = l_adminEmailInfo
		if (jexc != 0) {
			break
		}
		var l_adminUserEmailEventHandler int64 = jm_getInstance_2__hOU(AdminUserEmailEventHandlerSingletons__s_getInstance_0(), StaticPagesRequestHelper__uget_abeClientInformation(this), UserEmailEventNameData__sget_STOREGENERATINGSTATICPAGES())
		_ = l_adminUserEmailEventHandler
		if (jexc != 0) {
			break
		}
		var l_storeAdminUserEmailEventHandler int64 = jm_getInstance_3__hUOO(StoreAdminUserEmailEventHandlerSingletons__s_getInstance_0(), UserEmailEventNameData__sget_STOREGENERATINGSTATICPAGES(), StaticPagesRequestHelper__uget_abeClientInformation(this), l_storeFrontInterface)
		_ = l_storeAdminUserEmailEventHandler
		if (jexc != 0) {
			break
		}
		jm_receiveEmailInfo_2__hUO(l_storeAdminUserEmailEventHandler, UserEmailEventNameData__sget_STOREGENERATINGSTATICPAGES(), l_storeAdminEmailInfo)
		if (jexc != 0) {
			break
		}
		jm_receiveEmailInfo_2__hUO(l_adminUserEmailEventHandler, UserEmailEventNameData__sget_STOREGENERATINGSTATICPAGES(), l_adminEmailInfo)
		if (jexc != 0) {
			break
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_EMAILLOGGINGERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(StaticPagesRequestHelper__uget_logUtil(this), jgetf_FAILURE(StaticPagesRequestHelper__uget_commonStrings(this)), this, jr_literal(&jls_3c3c72fe2122, "email"), l_e)
			if (jexc != 0) {
				return 0
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func StaticPagesRequestHelper__m_generateStaticPages_0(this int64) int64 {
	for {
		var l_contentType int64 = jm_get_1__hO(AcceptableResponseGenerator__s_getInstance_0(), StaticPagesRequestHelper__uget_request(this))
		_ = l_contentType
		if (jexc != 0) {
			break
		}
		var l_searchRequest int64 = SearchRequest__new_6(0, StaticPagesRequestHelper__uget_searchParams(this), StaticPagesRequestHelper__uget_xslFile(this), l_contentType, jm_getPropertiesHashMap_0(this), jm_getPageContext_0(this))
		_ = l_searchRequest
		if (jexc != 0) {
			break
		}
		var l_success int64 = jm_generateAll_1__hS(ProductListingFactory__s_getInstance_1__hO(l_searchRequest), StaticPagesRequestHelper__uget_storeName(this))
		_ = l_success
		if (jexc != 0) {
			break
		}
		jm_email_0(this)
		if (jexc != 0) {
			break
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGS(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(StaticPagesRequestHelper__uget_logUtil(this), l_success, this, jr_literal(&jls_86c7fb7c4a43, "generateStaticPages()"))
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
		var l_error int64 = jr_literal(&jls_c30e433c3e78, "Failed to generate staticpages table")
		_ = l_error
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGSERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hUOSU(StaticPagesRequestHelper__uget_logUtil(this), jgetf_EXCEPTION(StaticPagesRequestHelper__uget_commonStrings(this)), this, jr_literal(&jls_86c7fb7c4a43, "generateStaticPages()"), l_e)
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
func StaticPagesRequestHelper__m_makePublic_0(this int64) int64 {
	for {
		var l_storeFrontInterface int64 = StoreFrontFactory__s_getInstance_1__hS(StaticPagesRequestHelper__uget_storeName(this))
		_ = l_storeFrontInterface
		if (jexc != 0) {
			break
		}
		var l_fromAbPath int64 = AbPath__new_2(jr_concat(jm_getTestHtmlPath_0(l_storeFrontInterface), jm_getStaticPath_0(l_storeFrontInterface)), jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()))
		_ = l_fromAbPath
		if (jexc != 0) {
			break
		}
		var l_toAbPath int64 = AbPath__new_2(jr_concat(jr_concat(jr_concat(URLGLOBALS__s_getWebappPath_0(), jm_getName_0(l_storeFrontInterface)), jgetf_SEPARATOR(AbPathData__s_getInstance_0())), jm_getStaticPath_0(l_storeFrontInterface)), jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()))
		_ = l_toAbPath
		if (jexc != 0) {
			break
		}
		jm_copy_2__hOO(FileUtil__s_getInstance_0(), l_fromAbPath, l_toAbPath)
		if (jexc != 0) {
			break
		}
		var l_success int64 = jr_literal(&jls_c981048c165d, "Made Public")
		_ = l_success
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGS(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(StaticPagesRequestHelper__uget_logUtil(this), l_success, this, jr_literal(&jls_4dde1707f300, "makePublic()"))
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
		var l_error int64 = jr_literal(&jls_bec45377a507, "Failed to makePublic")
		_ = l_error
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGSERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hUOSU(StaticPagesRequestHelper__uget_logUtil(this), jgetf_EXCEPTION(StaticPagesRequestHelper__uget_commonStrings(this)), this, jr_literal(&jls_4dde1707f300, "makePublic()"), l_e)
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
var jls_bb19811ba7c0 int64 = 0
var jls_3c3c72fe2122 int64 = 0
var jls_f8d103050d56 int64 = 0
var jls_7c7b56046060 int64 = 0
var jls_86c7fb7c4a43 int64 = 0
var jls_c30e433c3e78 int64 = 0
var jls_c981048c165d int64 = 0
var jls_4dde1707f300 int64 = 0
var jls_bec45377a507 int64 = 0

