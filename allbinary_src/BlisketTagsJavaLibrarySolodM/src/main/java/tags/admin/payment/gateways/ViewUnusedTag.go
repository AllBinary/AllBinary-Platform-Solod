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
// jpackage tags.admin.payment.gateways
// jclass ViewUnusedTag extends StoreValidationTransformTag
var ViewUnusedTag__sinit int64 = 0
func ViewUnusedTag__clinit() int64 {
	if (ViewUnusedTag__sinit != 0) {
		return 0
	}
	ViewUnusedTag__sinit = 1
	StoreValidationTransformTag__clinit()
	return 0
	return 0
}
func ViewUnusedTag__initFields(this int64) int64 {
	return 0
	return 0
}
func ViewUnusedTag__init_0(this int64) int64 {
	StoreValidationTransformTag__init_0(this)
	if (jexc != 0) {
		return 0
	}
	ViewUnusedTag__initFields(this)
	return 0
	return 0
}
func ViewUnusedTag__new_0() int64 {
	ViewUnusedTag__clinit()
	var this int64 = jnew(jcid_ViewUnusedTag, jsize_ViewUnusedTag)
	_ = this
	ViewUnusedTag__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func ViewUnusedTag__m_doStartTag_0(this int64) int64 {
	for {
		if jt(jb((jm_getCommand_0(this) != 0))) {
			if jt(jb((jm_compareTo_1__hS(jm_getCommand_0(this), GLOBALS2__sget_VIEW()) == 0))) {
				jm_setName_1__hS(this, jr_literal(&jls_86e24b230cb1, "Validation User View"))
				if (jexc != 0) {
					break
				}
				jm_setObjectFile_1__hS(this, jr_literal(&jls_ab9a436a8b8d, "views.admin.payment.gateways.SelectNewValidationView"))
				if (jexc != 0) {
					break
				}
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
		AbResponseHandler__s_sendJspTagRedirect_2__hUU(ViewUnusedTag__uget_pageContext(this), l_e)
		if (jexc != 0) {
			return 0
		}
		return ViewUnusedTag__uget_SKIP_BODY(this)
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
var jls_86e24b230cb1 int64 = 0
var jls_ab9a436a8b8d int64 = 0
var jls_c16a3d2490d5 int64 = 0
var jls_c86cc543c8f7 int64 = 0

