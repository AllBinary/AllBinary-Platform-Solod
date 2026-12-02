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
// jpackage tags.generic.basket
// jclass MiniBasketTag extends StoreValidationTransformTag
var MiniBasketTag__sinit int64 = 0
func MiniBasketTag__clinit() int64 {
	if (MiniBasketTag__sinit != 0) {
		return 0
	}
	MiniBasketTag__sinit = 1
	StoreValidationTransformTag__clinit()
	return 0
	return 0
}
func MiniBasketTag__initFields(this int64) int64 {
	return 0
	return 0
}
func MiniBasketTag__init_0(this int64) int64 {
	StoreValidationTransformTag__init_0(this)
	if (jexc != 0) {
		return 0
	}
	MiniBasketTag__initFields(this)
	return 0
	return 0
}
func MiniBasketTag__new_0() int64 {
	MiniBasketTag__clinit()
	var this int64 = jnew(jcid_MiniBasketTag, jsize_MiniBasketTag)
	_ = this
	MiniBasketTag__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func MiniBasketTag__m_doStartTag_0(this int64) int64 {
	for {
		jm_setName_1__hS(this, jr_literal(&jls_37ff60d278a8, "Mini Basket View"))
		if (jexc != 0) {
			break
		}
		jm_setObjectFile_1__hS(this, jr_literal(&jls_189a7531a749, "views.generic.basket.mini.ValidationView"))
		if (jexc != 0) {
			break
		}
		if jt(jb((jm_getCommand_0(this) != 0))) {
			if jt(jb((jm_compareTo_1__hS(jm_getCommand_0(this), GLOBALS2__sget_VIEW()) == 0))) {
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
	if ((jexc != 0) && (jr_catch(jcid_LicensingException))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		AbResponseHandler__s_sendJspTagLicensingRedirect_2__hUU(MiniBasketTag__uget_pageContext(this), l_e)
		if (jexc != 0) {
			return 0
		}
		return MiniBasketTag__uget_SKIP_BODY(this)
	} else if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		AbResponseHandler__s_sendJspTagRedirect_2__hUU(MiniBasketTag__uget_pageContext(this), l_e)
		if (jexc != 0) {
			return 0
		}
		return MiniBasketTag__uget_SKIP_BODY(this)
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
var jls_37ff60d278a8 int64 = 0
var jls_189a7531a749 int64 = 0
var jls_c16a3d2490d5 int64 = 0
var jls_c86cc543c8f7 int64 = 0

