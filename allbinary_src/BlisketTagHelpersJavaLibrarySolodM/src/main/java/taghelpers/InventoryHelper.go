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
// jpackage taghelpers
// jclass InventoryHelper extends TagHelper
// jfield InventoryHelper logUtil basicItemData weblisketSession response request streetAddress id searchRequest
var InventoryHelper__sinit int64 = 0
func InventoryHelper__clinit() int64 {
	if (InventoryHelper__sinit != 0) {
		return 0
	}
	InventoryHelper__sinit = 1
	TagHelper__clinit()
	return 0
	return 0
}
func InventoryHelper__initFields(this int64) int64 {
	InventoryHelper__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	InventoryHelper__uset_basicItemData(this, BasicItemData__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func InventoryHelper__init_2(this int64, p_propertiesHashMap int64, p_pageContext int64) int64 {
	var l_propertiesHashMap int64 = p_propertiesHashMap
	_ = l_propertiesHashMap
	var l_pageContext int64 = p_pageContext
	_ = l_pageContext
	TagHelper__init_0(this)
	if (jexc != 0) {
		return 0
	}
	InventoryHelper__initFields(this)
	InventoryHelper__uset_response(this, jm_getResponse_0(l_pageContext))
	if (jexc != 0) {
		return 0
	}
	InventoryHelper__uset_request(this, jm_getRequest_0(l_pageContext))
	if (jexc != 0) {
		return 0
	}
	var l_storeName int64 = jm_get_1__hS(l_propertiesHashMap, jgetf_NAME(StoreFrontData__s_getInstance_0()))
	_ = l_storeName
	if (jexc != 0) {
		return 0
	}
	var l_xslFile int64 = jm_get_1__hS(l_propertiesHashMap, jgetf_TEMPLATEFILENAME(TransformInfoData__s_getInstance_0()))
	_ = l_xslFile
	if (jexc != 0) {
		return 0
	}
	if jt(jb((l_storeName != 0))) {
		var l_storeFrontInterface int64 = StoreFrontFactory__s_getInstance_1__hS(l_storeName)
		_ = l_storeFrontInterface
		if (jexc != 0) {
			return 0
		}
		var l_contentType int64 = jm_get_1__hO(AcceptableResponseGenerator__s_getInstance_0(), InventoryHelper__uget_request(this))
		_ = l_contentType
		if (jexc != 0) {
			return 0
		}
		var l_searchParams int64 = SearchParams__new_1(InventoryHelper__uget_request(this))
		_ = l_searchParams
		if (jexc != 0) {
			return 0
		}
		InventoryHelper__uset_searchRequest(this, SearchRequest__new_6(l_storeFrontInterface, l_searchParams, l_xslFile, l_contentType, l_propertiesHashMap, l_pageContext))
		if (jexc != 0) {
			return 0
		}
	}
	jm_getFormData_0(this)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func InventoryHelper__new_2(p_propertiesHashMap int64, p_pageContext int64) int64 {
	InventoryHelper__clinit()
	var this int64 = jnew(jcid_InventoryHelper, jsize_InventoryHelper)
	_ = this
	InventoryHelper__init_2(this, p_propertiesHashMap, p_pageContext)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func InventoryHelper__m_getFormData_0(this int64) int64 {
	InventoryHelper__uset_id(this, jm_getParameter_1__hS(InventoryHelper__uget_request(this), jgetf_ID(InventoryHelper__uget_basicItemData(this))))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func InventoryHelper__m_viewSummary_0(this int64) int64 {
	for {
		var l_inventoryViewSearchInterface int64 = InventoryViewFactory__s_getInstance_1__hO(InventoryHelper__uget_searchRequest(this))
		_ = l_inventoryViewSearchInterface
		if (jexc != 0) {
			break
		}
		var l_result int64 = jm_getProduct_1__hS(l_inventoryViewSearchInterface, InventoryHelper__uget_id(this))
		_ = l_result
		if (jexc != 0) {
			break
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGS(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(InventoryHelper__uget_logUtil(this), jr_literal(&jls_6ddbd2afeca5, "Successfull Inventory View Summary"), this, jr_literal(&jls_d6d1d1ee2781, "viewSummary()"))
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
		var l_error int64 = jr_literal(&jls_ef485ad373a5, "Failed to View Summary")
		_ = l_error
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGSERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(InventoryHelper__uget_logUtil(this), jgetf_EXCEPTION(InventoryHelper__uget_commonStrings(this)), this, jr_literal(&jls_d6d1d1ee2781, "viewSummary()"), l_e)
			if (jexc != 0) {
				return 0
			}
		}
		return jr_concat(jr_concat(jr_concat(jr_concat(l_error, jr_literal(&jls_274ebe8249e6, "<br>")), jr_literal(&jls_65078d1a9ec5, "Exception: ")), jr_strOf(l_e)), jr_literal(&jls_274ebe8249e6, "<br>"))
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func InventoryHelper__m_search_0(this int64) int64 {
	for {
		var l_stringUtil int64 = StringUtil__s_getInstance_0()
		_ = l_stringUtil
		if (jexc != 0) {
			break
		}
		var l_keywords int64 = jm_get_1__hS(jm_get_0(jm_getParams_0(InventoryHelper__uget_searchRequest(this))), jgetf_KEYWORDS(InventoryHelper__uget_basicItemData(this)))
		_ = l_keywords
		if (jexc != 0) {
			break
		}
		if jt(jb((jt(jb((l_keywords == 0))) || jt(jb((jm_compareTo_1__hS(l_keywords, jgetf_EMPTY_STRING(l_stringUtil)) == 0)))))) {
			return jr_literal(&jls_4f7d1d04c36e, "Please enter a keyword in the search field above the Search button.")
		}
		var l_inventoryViewSearchInterface int64 = InventoryViewFactory__s_getInstance_1__hO(InventoryHelper__uget_searchRequest(this))
		_ = l_inventoryViewSearchInterface
		if (jexc != 0) {
			break
		}
		var l_result int64 = jm_searchSingleDynamicPage_0(l_inventoryViewSearchInterface)
		_ = l_result
		if (jexc != 0) {
			break
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGS(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(InventoryHelper__uget_logUtil(this), jr_literal(&jls_5abb5444b9cc, "Successful Inventory Dynamic Search"), this, jr_literal(&jls_d507c36c45df, "searchSingleDynamicPage()"))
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
		var l_error int64 = jr_literal(&jls_b253e9e1c0f8, "Failed to search Inventory by keyword")
		_ = l_error
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGSERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(InventoryHelper__uget_logUtil(this), jgetf_EXCEPTION(InventoryHelper__uget_commonStrings(this)), this, jr_literal(&jls_d507c36c45df, "searchSingleDynamicPage()"), l_e)
			if (jexc != 0) {
				return 0
			}
		}
		return jr_concat(jr_concat(jr_concat(jr_concat(l_error, jr_literal(&jls_274ebe8249e6, "<br>")), jr_literal(&jls_65078d1a9ec5, "Exception: ")), jr_strOf(l_e)), jr_literal(&jls_274ebe8249e6, "<br>"))
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
var jls_6ddbd2afeca5 int64 = 0
var jls_d6d1d1ee2781 int64 = 0
var jls_ef485ad373a5 int64 = 0
var jls_274ebe8249e6 int64 = 0
var jls_65078d1a9ec5 int64 = 0
var jls_4f7d1d04c36e int64 = 0
var jls_5abb5444b9cc int64 = 0
var jls_d507c36c45df int64 = 0
var jls_b253e9e1c0f8 int64 = 0

