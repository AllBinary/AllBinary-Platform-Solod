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
// jpackage taghelpers.transform.info
// jclass TransformInfoRequestHelper extends ModifyTable
// jfield TransformInfoRequestHelper logUtil transformInfoInterface
var TransformInfoRequestHelper__sinit int64 = 0
func TransformInfoRequestHelper__clinit() int64 {
	if (TransformInfoRequestHelper__sinit != 0) {
		return 0
	}
	TransformInfoRequestHelper__sinit = 1
	ModifyTable__clinit()
	return 0
	return 0
}
func TransformInfoRequestHelper__initFields(this int64) int64 {
	TransformInfoRequestHelper__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func TransformInfoRequestHelper__init_2(this int64, p_propertiesHashMap int64, p_pageContext int64) int64 {
	var l_propertiesHashMap int64 = p_propertiesHashMap
	_ = l_propertiesHashMap
	var l_pageContext int64 = p_pageContext
	_ = l_pageContext
	ModifyTable__init_0(this)
	if (jexc != 0) {
		return 0
	}
	TransformInfoRequestHelper__initFields(this)
	TransformInfoRequestHelper__uset_transformInfoInterface(this, TransformInfoHttpStoreNoManipulation__new_2(l_propertiesHashMap, l_pageContext))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func TransformInfoRequestHelper__new_2(p_propertiesHashMap int64, p_pageContext int64) int64 {
	TransformInfoRequestHelper__clinit()
	var this int64 = jnew(jcid_TransformInfoRequestHelper, jsize_TransformInfoRequestHelper)
	_ = this
	TransformInfoRequestHelper__init_2(this, p_propertiesHashMap, p_pageContext)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func TransformInfoRequestHelper__m_update_0(this int64) int64 {
	for {
		var l_success int64 = jr_literal(&jls_c81a0eee5f29, "Updated Successfully")
		_ = l_success
		var l_hashMapData int64 = jm_toHashMap_0(TransformInfoRequestHelper__uget_transformInfoInterface(this))
		_ = l_hashMapData
		if (jexc != 0) {
			break
		}
		jm_update_1__hO(TransformInfoEntityBuilder__s_getInstance_0(), l_hashMapData)
		if (jexc != 0) {
			break
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGS(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(TransformInfoRequestHelper__uget_logUtil(this), l_success, this, jr_literal(&jls_50014ca3a348, "update()"))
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
			jm_put_4__hSOSU(TransformInfoRequestHelper__uget_logUtil(this), jgetf_EXCEPTION(TransformInfoRequestHelper__uget_commonStrings(this)), this, jr_literal(&jls_50014ca3a348, "update()"), l_e)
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
func TransformInfoRequestHelper__m_insert_0(this int64) int64 {
	for {
		var l_success int64 = jr_literal(&jls_9ffce084ba96, "Added TransformInfo Successfully")
		_ = l_success
		var l_values int64 = jm_toVector_0(TransformInfoRequestHelper__uget_transformInfoInterface(this))
		_ = l_values
		if (jexc != 0) {
			break
		}
		jm_insert_1__hO(TransformInfoEntityBuilder__s_getInstance_0(), l_values)
		if (jexc != 0) {
			break
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGS(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(TransformInfoRequestHelper__uget_logUtil(this), l_success, this, jr_literal(&jls_aa15dcbfb86f, "insert()"))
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
		var l_error int64 = jr_literal(&jls_3bdd92ae3caf, "Failed to add storefronts table")
		_ = l_error
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGSERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(TransformInfoRequestHelper__uget_logUtil(this), jgetf_EXCEPTION(TransformInfoRequestHelper__uget_commonStrings(this)), this, jr_literal(&jls_aa15dcbfb86f, "insert()"), l_e)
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
func TransformInfoRequestHelper__m_delete_0(this int64) int64 {
	for {
		var l_success int64 = jr_literal(&jls_8781f96c7ae9, "Delete Successfully")
		_ = l_success
		jm_delete_1__hO(TransformInfoEntityBuilder__s_getInstance_0(), jm_getKey_0(TransformInfoRequestHelper__uget_transformInfoInterface(this)))
		if (jexc != 0) {
			break
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGS(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(TransformInfoRequestHelper__uget_logUtil(this), l_success, this, jr_literal(&jls_096090baca91, "delete()"))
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
			jm_put_4__hSOSU(TransformInfoRequestHelper__uget_logUtil(this), jgetf_EXCEPTION(TransformInfoRequestHelper__uget_commonStrings(this)), this, jr_literal(&jls_096090baca91, "delete()"), l_e)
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
var jls_9ffce084ba96 int64 = 0
var jls_aa15dcbfb86f int64 = 0
var jls_3bdd92ae3caf int64 = 0
var jls_8781f96c7ae9 int64 = 0
var jls_096090baca91 int64 = 0
var jls_2baadc2050e0 int64 = 0

