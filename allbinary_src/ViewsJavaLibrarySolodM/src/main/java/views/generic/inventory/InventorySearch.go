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
// jpackage views.generic.inventory
// jclass InventorySearch extends Object implements InventoryViewSearchInterface
// jfield InventorySearch logUtil commonStrings basicItemData searchRequest
var InventorySearch__sinit int64 = 0
func InventorySearch__clinit() int64 {
	if (InventorySearch__sinit != 0) {
		return 0
	}
	InventorySearch__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func InventorySearch__initFields(this int64) int64 {
	InventorySearch__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	InventorySearch__uset_commonStrings(this, CommonStrings__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	InventorySearch__uset_basicItemData(this, BasicItemData__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func InventorySearch__init_1(this int64, p_searchRequest int64) int64 {
	var l_searchRequest int64 = p_searchRequest
	_ = l_searchRequest
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	InventorySearch__initFields(this)
	InventorySearch__uset_searchRequest(this, l_searchRequest)
	return 0
	return 0
}
func InventorySearch__new_1(p_searchRequest int64) int64 {
	InventorySearch__clinit()
	var this int64 = jnew(jcid_InventorySearch, jsize_InventorySearch)
	_ = this
	InventorySearch__init_1(this, p_searchRequest)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func InventorySearch__m_searchSingleStaticPage_0(this int64) int64 {
	for {
		var l_storeFront int64 = jm_getStoreFront_0(InventorySearch__uget_searchRequest(this))
		_ = l_storeFront
		if (jexc != 0) {
			break
		}
		var l_searchParams int64 = jm_getParams_0(InventorySearch__uget_searchRequest(this))
		_ = l_searchParams
		if (jexc != 0) {
			break
		}
		var l_columnValueHashMap int64 = jm_get_0(l_searchParams)
		_ = l_columnValueHashMap
		if (jexc != 0) {
			break
		}
		var l_file int64 = jm_getFile_2__hSS(StaticPagesEntity__new_0(), jm_getName_0(l_storeFront), jm_all_1__hO(Replace__new_2(jr_literal(&jls_aaaff090d801, "-"), jgetf_SPACE(CommonSeps__s_getInstance_0())), jm_get_1__hS(l_columnValueHashMap, jgetf_KEYWORDS(InventorySearch__uget_basicItemData(this)))))
		_ = l_file
		if (jexc != 0) {
			break
		}
		if jt(jm_isEmpty_1__hS(StringValidationUtil__s_getInstance_0(), l_file)) {
			return 0
		} else {
			var l_stringBuffer int64 = StringMaker__new_0()
			_ = l_stringBuffer
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, jm_getCurrentHostName_0(l_storeFront))
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, jm_getCurrentHostNamePath_0(l_storeFront))
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, jm_getStaticPath_0(l_storeFront))
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, l_file)
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, jm_getEndPage_0(jm_getParams_0(InventorySearch__uget_searchRequest(this))))
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, jgetf_EXTENSION_SEP(AbPathData__s_getInstance_0()))
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, jgetf_DEFAULT(InputOutputTypeData__s_getInstance_0()))
			if (jexc != 0) {
				break
			}
			var l_filePath int64 = jm_all_1__hS(Replace__new_2(jgetf_SPACE(CommonSeps__s_getInstance_0()), jr_literal(&jls_e349c5baf3cc, "%20")), jm_toString_0(l_stringBuffer))
			_ = l_filePath
			if (jexc != 0) {
				break
			}
			return l_filePath
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_PRODUCTSEARCHLOGGING(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(InventorySearch__uget_logUtil(this), jgetf_FAILURE(InventorySearch__uget_commonStrings(this)), this, jr_literal(&jls_297aae114397, "searchSingleStaticPage"), l_e)
			if (jexc != 0) {
				return 0
			}
		}
		jthrow(Exception__new_1(jr_literal(&jls_3f89fbe46eeb, "Failed retrieve Single Product Page Static")))
		if (jexc != 0) {
			return 0
		}
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func InventorySearch__m_searchSingleDynamicPage_0(this int64) int64 {
	for {
		var l_str int64 = jm_search_0(this)
		_ = l_str
		if (jexc != 0) {
			break
		}
		return jr_aget(l_str, jm_intValue_0(jm_getStartPageInt_0(jm_getParams_0(InventorySearch__uget_searchRequest(this)))))
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_PRODUCTSEARCHLOGGINGERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(InventorySearch__uget_logUtil(this), jgetf_FAILURE(InventorySearch__uget_commonStrings(this)), this, jr_literal(&jls_219d2311a985, "searchSingleDynamicPage"), l_e)
			if (jexc != 0) {
				return 0
			}
		}
		jthrow(Exception__new_1(jr_literal(&jls_32d725d367b9, "Failed retrieve Single Product Page Dynamically")))
		if (jexc != 0) {
			return 0
		}
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func InventorySearch__m_search_0(this int64) int64 {
	var l_abeClientInformation int64 = ServiceClientInformationInterfaceFactory__s_getInstance_0()
	_ = l_abeClientInformation
	if (jexc != 0) {
		return 0
	}
	var l_inventorySearchUtil int64 = InventorySearchUtil__s_getInstance_0()
	_ = l_inventorySearchUtil
	if (jexc != 0) {
		return 0
	}
	var l_vector int64 = jm_getBasicItemIdColumn_1__hO(l_inventorySearchUtil, InventorySearch__uget_searchRequest(this))
	_ = l_vector
	if (jexc != 0) {
		return 0
	}
	return jm_search_3__hOOO(l_inventorySearchUtil, l_abeClientInformation, InventorySearch__uget_searchRequest(this), l_vector)
	return 0
	return 0
}
func InventorySearch__m_getProduct_1__pS(this int64, p_product int64) int64 {
	var l_product int64 = p_product
	_ = l_product
	var l_abeClientInformation int64 = ServiceClientInformationInterfaceFactory__s_getInstance_0()
	_ = l_abeClientInformation
	if (jexc != 0) {
		return 0
	}
	return jm_getProduct_3__hOOS(InventorySearchProductUtil__s_getInstance_0(), l_abeClientInformation, InventorySearch__uget_searchRequest(this), l_product)
	return 0
	return 0
}
var jls_aaaff090d801 int64 = 0
var jls_e349c5baf3cc int64 = 0
var jls_297aae114397 int64 = 0
var jls_3f89fbe46eeb int64 = 0
var jls_219d2311a985 int64 = 0
var jls_32d725d367b9 int64 = 0

