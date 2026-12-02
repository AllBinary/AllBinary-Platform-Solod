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
// jpackage tags.admin
// jclass DateRangeOrderHistoryTag extends StoreValidationTransformTag
// jfield DateRangeOrderHistoryTag logUtil status
var DateRangeOrderHistoryTag__sinit int64 = 0
func DateRangeOrderHistoryTag__clinit() int64 {
	if (DateRangeOrderHistoryTag__sinit != 0) {
		return 0
	}
	DateRangeOrderHistoryTag__sinit = 1
	StoreValidationTransformTag__clinit()
	return 0
	return 0
}
func DateRangeOrderHistoryTag__initFields(this int64) int64 {
	DateRangeOrderHistoryTag__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func DateRangeOrderHistoryTag__init_0(this int64) int64 {
	StoreValidationTransformTag__init_0(this)
	if (jexc != 0) {
		return 0
	}
	DateRangeOrderHistoryTag__initFields(this)
	return 0
	return 0
}
func DateRangeOrderHistoryTag__new_0() int64 {
	DateRangeOrderHistoryTag__clinit()
	var this int64 = jnew(jcid_DateRangeOrderHistoryTag, jsize_DateRangeOrderHistoryTag)
	_ = this
	DateRangeOrderHistoryTag__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func DateRangeOrderHistoryTag__m_setStatus_1__pS(this int64, p_value int64) int64 {
	var l_value int64 = p_value
	_ = l_value
	DateRangeOrderHistoryTag__uset_status(this, l_value)
	return 0
	return 0
}
func DateRangeOrderHistoryTag__m_doStartTag_0(this int64) int64 {
	for {
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_JSPTAG(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(DateRangeOrderHistoryTag__uget_logUtil(this), jr_literal(&jls_f641c888dd3e, "Tag Start"), this, jgetf_DO_START_TAG(DateRangeOrderHistoryTag__uget_tagStrings(this)))
			if (jexc != 0) {
				break
			}
		}
		jm_setName_1__hS(this, jr_literal(&jls_cc71e979e40a, "Range Order History View"))
		if (jexc != 0) {
			break
		}
		jm_setObjectFile_1__hS(this, jr_literal(&jls_4661cdf97d82, "views.admin.orderhistory.DateRangeOrderHistoryView"))
		if (jexc != 0) {
			break
		}
		if jt(jb((jm_getCommand_0(this) != 0))) {
			if jt(jb((jm_compareTo_1__hU(jm_getCommand_0(this), GLOBALS2__sget_VIEW()) == 0))) {
			} else {
				jthrow(Exception__new_1(jr_concat(jr_literal(&jls_c16a3d2490d5, "No Such View Command: "), jr_strOf(jm_getCommand_0(this)))))
				if (jexc != 0) {
					break
				}
			}
			return StoreValidationTransformTag__m_doStartTag_0(this)
		}
		jthrow(Exception__new_1(jr_literal(&jls_c86cc543c8f7, "Command Null")))
		if (jexc != 0) {
			break
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		AbResponseHandler__s_sendJspTagRedirect_2__hUU(DateRangeOrderHistoryTag__uget_pageContext(this), l_e)
		if (jexc != 0) {
			return 0
		}
		return DateRangeOrderHistoryTag__uget_SKIP_BODY(this)
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
var jls_f641c888dd3e int64 = 0
var jls_cc71e979e40a int64 = 0
var jls_4661cdf97d82 int64 = 0
var jls_c16a3d2490d5 int64 = 0
var jls_c86cc543c8f7 int64 = 0

