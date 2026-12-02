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
// jpackage tags.generic.inventory
// jclass InventoryTag extends StoreValidationTransformTag
// jfield InventoryTag logUtil
var InventoryTag__sinit int64 = 0
func InventoryTag__clinit() int64 {
	if (InventoryTag__sinit != 0) {
		return 0
	}
	InventoryTag__sinit = 1
	StoreValidationTransformTag__clinit()
	return 0
	return 0
}
func InventoryTag__initFields(this int64) int64 {
	InventoryTag__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func InventoryTag__init_0(this int64) int64 {
	StoreValidationTransformTag__init_0(this)
	if (jexc != 0) {
		return 0
	}
	InventoryTag__initFields(this)
	return 0
	return 0
}
func InventoryTag__new_0() int64 {
	InventoryTag__clinit()
	var this int64 = jnew(jcid_InventoryTag, jsize_InventoryTag)
	_ = this
	InventoryTag__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func InventoryTag__m_search_0(this int64) int64 {
	for {
		var l_anyType int64 = jm_getInstance_2__hUU(InventoryHelperFactory__new_0(), jm_getPropertiesHashMap_0(this), InventoryTag__uget_pageContext(this))
		_ = l_anyType
		if (jexc != 0) {
			break
		}
		var l_addressHelperClass int64 = jr_classNameOf(l_anyType)
		_ = l_addressHelperClass
		if (jexc != 0) {
			break
		}
		var l_method int64 = jm_getMethod_2__hSN(l_addressHelperClass, jr_literal(&jls_6eb5d1a555e1, "search"), 0)
		_ = l_method
		if (jexc != 0) {
			break
		}
		var l_result int64 = jm_invoke_2__hON(l_method, l_anyType, 0)
		_ = l_result
		if (jexc != 0) {
			break
		}
		jm_print_1__hS(jm_getOut_0(InventoryTag__uget_pageContext(this)), l_result)
		if (jexc != 0) {
			break
		}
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
		var l_error int64 = jr_literal(&jls_b253e9e1c0f8, "Failed to search Inventory by keyword")
		_ = l_error
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGSERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(InventoryTag__uget_logUtil(this), jgetf_EXCEPTION(InventoryTag__uget_commonStrings(this)), this, jr_literal(&jls_88561229f084, "search()"), l_e)
			if (jexc != 0) {
				return 0
			}
		}
		for {
			jm_print_1__hS(jm_getOut_0(InventoryTag__uget_pageContext(this)), jr_concat(l_error, jr_literal(&jls_274ebe8249e6, "<br>")))
			if (jexc != 0) {
				break
			}
			jm_print_1__hS(jm_getOut_0(InventoryTag__uget_pageContext(this)), jr_concat(jr_concat(jr_literal(&jls_65078d1a9ec5, "Exception: "), jr_strOf(l_e)), jr_literal(&jls_274ebe8249e6, "<br>")))
			if (jexc != 0) {
				break
			}
			break
		}
		if ((jexc != 0) && (jr_catch(jcid_Exception))) {
			var l_e2 int64 = jexc
			_ = l_e2
			jexc = 0
			if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_LICENSINGERROR(LogConfigTypeFactory__s_getInstance_0()))) {
				jm_put_4__hSOSU(InventoryTag__uget_logUtil(this), jr_literal(&jls_8ef77b053b97, "Exception in Exception Handling"), this, jr_literal(&jls_88561229f084, "search()"), l_e)
				if (jexc != 0) {
					return 0
				}
			}
		}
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
func InventoryTag__m_viewSummary_0(this int64) int64 {
	for {
		var l_anyType int64 = jm_getInstance_2__hUU(InventoryHelperFactory__new_0(), jm_getPropertiesHashMap_0(this), InventoryTag__uget_pageContext(this))
		_ = l_anyType
		if (jexc != 0) {
			break
		}
		var l_helperClass int64 = jr_classNameOf(l_anyType)
		_ = l_helperClass
		if (jexc != 0) {
			break
		}
		var l_method int64 = jm_getMethod_2__hSN(l_helperClass, jr_literal(&jls_c36d6021ba8a, "viewSummary"), 0)
		_ = l_method
		if (jexc != 0) {
			break
		}
		var l_result int64 = jm_invoke_2__hON(l_method, l_anyType, 0)
		_ = l_result
		if (jexc != 0) {
			break
		}
		jm_print_1__hS(jm_getOut_0(InventoryTag__uget_pageContext(this)), l_result)
		if (jexc != 0) {
			break
		}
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
		var l_error int64 = jr_literal(&jls_ef485ad373a5, "Failed to View Summary")
		_ = l_error
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGSERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(InventoryTag__uget_logUtil(this), jgetf_EXCEPTION(InventoryTag__uget_commonStrings(this)), this, jr_literal(&jls_d6d1d1ee2781, "viewSummary()"), l_e)
			if (jexc != 0) {
				return 0
			}
		}
		for {
			jm_print_1__hS(jm_getOut_0(InventoryTag__uget_pageContext(this)), jr_concat(l_error, jr_literal(&jls_274ebe8249e6, "<br>")))
			if (jexc != 0) {
				break
			}
			jm_print_1__hS(jm_getOut_0(InventoryTag__uget_pageContext(this)), jr_concat(jr_concat(jr_literal(&jls_65078d1a9ec5, "Exception: "), jr_strOf(l_e)), jr_literal(&jls_274ebe8249e6, "<br>")))
			if (jexc != 0) {
				break
			}
			break
		}
		if ((jexc != 0) && (jr_catch(jcid_Exception))) {
			var l_e2 int64 = jexc
			_ = l_e2
			jexc = 0
			if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_LICENSINGERROR(LogConfigTypeFactory__s_getInstance_0()))) {
				jm_put_4__hSOSU(InventoryTag__uget_logUtil(this), jr_literal(&jls_8ef77b053b97, "Exception in Exception Handling"), this, jr_literal(&jls_8d9cfbc3767b, "viewSummary())"), l_e)
				if (jexc != 0) {
					return 0
				}
			}
		}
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
func InventoryTag__m_doStartTag_0(this int64) int64 {
	for {
		if jt(jb((jm_getCommand_0(this) != 0))) {
			if jt(jb((jm_compareTo_1__hS(jm_getCommand_0(this), GLOBALS2__sget_SEARCH()) == 0))) {
				jm_setName_1__hS(this, jr_literal(&jls_3928bdfb944c, "Basic Search Inventory View"))
				if (jexc != 0) {
					break
				}
				jm_setObjectFile_1__hS(this, jr_literal(&jls_252d45acbdd7, "views.generic.inventory.AutoSearchValidationInventoryView"))
				if (jexc != 0) {
					break
				}
				jm_search_0(this)
				if (jexc != 0) {
					break
				}
				return InventoryTag__uget_EVAL_BODY_INCLUDE(this)
			} else if jt(jb((jm_compareTo_1__hS(jm_getCommand_0(this), GLOBALS2__sget_VIEWSUMMARY()) == 0))) {
				jm_setName_1__hS(this, jr_literal(&jls_81cc4ecb6484, "Basic Inventory View"))
				if (jexc != 0) {
					break
				}
				jm_setObjectFile_1__hS(this, jr_literal(&jls_eb219a26b5a6, "views.generic.inventory.AutoValidationInventoryView"))
				if (jexc != 0) {
					break
				}
				jm_viewSummary_0(this)
				if (jexc != 0) {
					break
				}
				return InventoryTag__uget_EVAL_BODY_INCLUDE(this)
			} else if jt(jb((jm_compareTo_1__hU(jm_getCommand_0(this), GLOBALS2__sget_VIEW()) == 0))) {
				jm_setName_1__hS(this, jr_literal(&jls_81cc4ecb6484, "Basic Inventory View"))
				if (jexc != 0) {
					break
				}
				jm_setObjectFile_1__hS(this, jr_literal(&jls_eb219a26b5a6, "views.generic.inventory.AutoValidationInventoryView"))
				if (jexc != 0) {
					break
				}
				return StoreValidationTransformTag__m_doStartTag_0(this)
			} else {
				jthrow(Exception__new_1(jr_concat(jr_literal(&jls_c16a3d2490d5, "No Such View Command: "), jr_strOf(jm_getCommand_0(this)))))
				if (jexc != 0) {
					break
				}
			}
		}
		jthrow(Exception__new_1(jr_literal(&jls_c86cc543c8f7, "Command Null")))
		if (jexc != 0) {
			break
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_LicensingException))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		AbResponseHandler__s_sendJspTagLicensingRedirect_2__hUU(InventoryTag__uget_pageContext(this), l_e)
		if (jexc != 0) {
			return 0
		}
		return InventoryTag__uget_SKIP_BODY(this)
	} else if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		AbResponseHandler__s_sendJspTagRedirect_2__hUU(InventoryTag__uget_pageContext(this), l_e)
		if (jexc != 0) {
			return 0
		}
		return InventoryTag__uget_SKIP_BODY(this)
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
var jls_6eb5d1a555e1 int64 = 0
var jls_b253e9e1c0f8 int64 = 0
var jls_88561229f084 int64 = 0
var jls_274ebe8249e6 int64 = 0
var jls_65078d1a9ec5 int64 = 0
var jls_8ef77b053b97 int64 = 0
var jls_c36d6021ba8a int64 = 0
var jls_ef485ad373a5 int64 = 0
var jls_d6d1d1ee2781 int64 = 0
var jls_8d9cfbc3767b int64 = 0
var jls_3928bdfb944c int64 = 0
var jls_252d45acbdd7 int64 = 0
var jls_81cc4ecb6484 int64 = 0
var jls_eb219a26b5a6 int64 = 0
var jls_c16a3d2490d5 int64 = 0
var jls_c86cc543c8f7 int64 = 0

