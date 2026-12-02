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
// jclass StoreFrontsTag extends TableTag
// jfield StoreFrontsTag logUtil
var StoreFrontsTag__sinit int64 = 0
func StoreFrontsTag__clinit() int64 {
	if (StoreFrontsTag__sinit != 0) {
		return 0
	}
	StoreFrontsTag__sinit = 1
	TableTag__clinit()
	return 0
	return 0
}
func StoreFrontsTag__initFields(this int64) int64 {
	StoreFrontsTag__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func StoreFrontsTag__init_0(this int64) int64 {
	TableTag__init_0(this)
	if (jexc != 0) {
		return 0
	}
	StoreFrontsTag__initFields(this)
	jm_setTagHelperFactory_1__hO(this, StoreFrontsHelperFactory__new_0())
	if (jexc != 0) {
		return 0
	}
	jm_setTagRequestHelperFactory_1__hO(this, StoreFrontsRequestHelperFactory__new_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func StoreFrontsTag__new_0() int64 {
	StoreFrontsTag__clinit()
	var this int64 = jnew(jcid_StoreFrontsTag, jsize_StoreFrontsTag)
	_ = this
	StoreFrontsTag__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func StoreFrontsTag__m_generateSelect_0(this int64) int64 {
	for {
		var l_anyType int64 = jm_getInstance_2__hUU(jm_getTagHelperFactoryInterface_0(this), jm_getPropertiesHashMap_0(this), StoreFrontsTag__uget_pageContext(this))
		_ = l_anyType
		if (jexc != 0) {
			break
		}
		var l_method int64 = jm_getMethod_2__hSN(jr_classNameOf(l_anyType), jr_literal(&jls_508bc13a6a0b, "generateSelect"), 0)
		_ = l_method
		if (jexc != 0) {
			break
		}
		var l_result int64 = jm_invoke_2__hON(l_method, l_anyType, 0)
		_ = l_result
		if (jexc != 0) {
			break
		}
		return l_result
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
		var l_error int64 = jr_literal(&jls_3b84df49793a, "Failed to generate storefronts select")
		_ = l_error
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGSERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(StoreFrontsTag__uget_logUtil(this), jgetf_EXCEPTION(StoreFrontsTag__uget_commonStrings(this)), this, jr_literal(&jls_4183c17eb7db, "generateSelect()"), l_e)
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
func StoreFrontsTag__m_install_0(this int64) int64 {
	for {
		var l_anyType int64 = jm_getInstance_2__hUU(jm_getTagRequestHelperFactoryInterface_0(this), jm_getPropertiesHashMap_0(this), StoreFrontsTag__uget_pageContext(this))
		_ = l_anyType
		if (jexc != 0) {
			break
		}
		var l_method int64 = jm_getMethod_2__hSN(jr_classNameOf(l_anyType), jr_literal(&jls_64c129b5e494, "install"), 0)
		_ = l_method
		if (jexc != 0) {
			break
		}
		var l_result int64 = jm_invoke_2__hON(l_method, l_anyType, 0)
		_ = l_result
		if (jexc != 0) {
			break
		}
		return l_result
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
		var l_error int64 = jr_literal(&jls_3b84df49793a, "Failed to generate storefronts select")
		_ = l_error
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGSERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(StoreFrontsTag__uget_logUtil(this), jgetf_EXCEPTION(StoreFrontsTag__uget_commonStrings(this)), this, jr_literal(&jls_4183c17eb7db, "generateSelect()"), l_e)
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
func StoreFrontsTag__m_sendStoreCreatedEmails_0(this int64) int64 {
	for {
		var l_anyType int64 = jm_getInstance_2__hUU(jm_getTagRequestHelperFactoryInterface_0(this), jm_getPropertiesHashMap_0(this), StoreFrontsTag__uget_pageContext(this))
		_ = l_anyType
		if (jexc != 0) {
			break
		}
		var l_method int64 = jm_getMethod_2__hSN(jr_classNameOf(l_anyType), jr_literal(&jls_b414675eb41b, "sendStoreCreatedEmails"), 0)
		_ = l_method
		if (jexc != 0) {
			break
		}
		var l_result int64 = jm_invoke_2__hON(l_method, l_anyType, 0)
		_ = l_result
		if (jexc != 0) {
			break
		}
		return l_result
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
		var l_error int64 = jr_literal(&jls_fb82899d6b0c, "Failed to send email")
		_ = l_error
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGSERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(StoreFrontsTag__uget_logUtil(this), jgetf_EXCEPTION(StoreFrontsTag__uget_commonStrings(this)), this, jr_literal(&jls_325735917516, "sendStoreCreatedEmails()"), l_e)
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
func StoreFrontsTag__m_doStartTag_0(this int64) int64 {
	for {
		if jt(jm_isEnabled_0(this)) {
			if jt(jb((jm_getCommand_0(this) != 0))) {
				var l_storeFrontData int64 = StoreFrontData__s_getInstance_0()
				_ = l_storeFrontData
				if (jexc != 0) {
					break
				}
				if jt(jb((jm_compareTo_1__hS(jm_getCommand_0(this), jgetf_SELECT(l_storeFrontData)) == 0))) {
					jm_print_1(jm_getOut_0(StoreFrontsTag__uget_pageContext(this)), jr_strOf(jm_generateSelect_0(this)))
					if (jexc != 0) {
						break
					}
				} else if jt(jb((jm_compareTo_1__hS(jm_getCommand_0(this), jgetf_INSTALL(l_storeFrontData)) == 0))) {
					jm_put_2__hSU(jm_getPropertiesHashMap_0(this), jr_literal(&jls_a3b445a9a9ee, "current"), jm_getCurrent_0(this))
					if (jexc != 0) {
						break
					}
					jm_put_2__hSU(jm_getPropertiesHashMap_0(this), jr_literal(&jls_d6f0a25451b7, "total"), jm_getTotal_0(this))
					if (jexc != 0) {
						break
					}
					if jt(jb((jm_intValue_0(jm_getCurrent_0(this)) == jm_intValue_0(jm_getTotal_0(this))))) {
						return TagSupport__sget_EVAL_BODY_INCLUDE()
					}
					jm_install_0(this)
					if (jexc != 0) {
						break
					}
				} else if jt(jb((jm_compareTo_1__hS(jm_getCommand_0(this), jgetf_INSTALL_COMPLETE(l_storeFrontData)) == 0))) {
					jm_sendStoreCreatedEmails_0(this)
					if (jexc != 0) {
						break
					}
				} else {
					return TableTag__m_doStartTag_0(this)
				}
			}
		}
		return StoreFrontsTag__uget_SKIP_BODY(this)
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_LicensingException))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		AbResponseHandler__s_sendJspTagLicensingRedirect_2__hUU(StoreFrontsTag__uget_pageContext(this), l_e)
		if (jexc != 0) {
			return 0
		}
		return StoreFrontsTag__uget_SKIP_BODY(this)
	} else if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		AbResponseHandler__s_sendJspTagRedirect_2__hUU(StoreFrontsTag__uget_pageContext(this), l_e)
		if (jexc != 0) {
			return 0
		}
		return StoreFrontsTag__uget_SKIP_BODY(this)
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
var jls_508bc13a6a0b int64 = 0
var jls_3b84df49793a int64 = 0
var jls_4183c17eb7db int64 = 0
var jls_64c129b5e494 int64 = 0
var jls_b414675eb41b int64 = 0
var jls_fb82899d6b0c int64 = 0
var jls_325735917516 int64 = 0
var jls_a3b445a9a9ee int64 = 0
var jls_d6f0a25451b7 int64 = 0

