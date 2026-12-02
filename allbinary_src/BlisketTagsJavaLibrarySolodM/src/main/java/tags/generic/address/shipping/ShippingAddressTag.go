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
// jpackage tags.generic.address.shipping
// jclass ShippingAddressTag extends StoreValidationTransformTag
// jfield ShippingAddressTag value
var ShippingAddressTag__sinit int64 = 0
func ShippingAddressTag__clinit() int64 {
	if (ShippingAddressTag__sinit != 0) {
		return 0
	}
	ShippingAddressTag__sinit = 1
	StoreValidationTransformTag__clinit()
	return 0
	return 0
}
func ShippingAddressTag__initFields(this int64) int64 {
	return 0
	return 0
}
func ShippingAddressTag__init_0(this int64) int64 {
	StoreValidationTransformTag__init_0(this)
	if (jexc != 0) {
		return 0
	}
	ShippingAddressTag__initFields(this)
	return 0
	return 0
}
func ShippingAddressTag__new_0() int64 {
	ShippingAddressTag__clinit()
	var this int64 = jnew(jcid_ShippingAddressTag, jsize_ShippingAddressTag)
	_ = this
	ShippingAddressTag__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func ShippingAddressTag__m_doStartTag_0(this int64) int64 {
	for {
		if jt(jb((jm_getCommand_0(this) != 0))) {
			if jt(jb((jm_compareTo_1__hS(jm_getCommand_0(this), GLOBALS2__sget_VIEW()) == 0))) {
				jm_setName_1__hS(this, jr_literal(&jls_fdd629c89517, "Basic Shipping Address View"))
				if (jexc != 0) {
					break
				}
				jm_setObjectFile_1__hS(this, jr_literal(&jls_cd2bbf41ea0f, "views.generic.address.shipping.ViewShippingAddressesView"))
				if (jexc != 0) {
					break
				}
			} else if jt(jb((jm_compareTo_1__hS(jm_getCommand_0(this), GLOBALS2__sget_EDIT()) == 0))) {
				jm_setName_1__hS(this, jr_literal(&jls_fdd629c89517, "Basic Shipping Address View"))
				if (jexc != 0) {
					break
				}
				jm_setObjectFile_1__hS(this, jr_literal(&jls_e496811123cd, "views.generic.address.shipping.EditShippingAddressesView"))
				if (jexc != 0) {
					break
				}
			} else if jt(jb((jm_compareTo_1__hS(jm_getCommand_0(this), GLOBALS2__sget_NEW()) == 0))) {
				jm_setName_1__hS(this, jr_literal(&jls_fdd629c89517, "Basic Shipping Address View"))
				if (jexc != 0) {
					break
				}
				jm_setObjectFile_1__hS(this, jr_literal(&jls_bfb4116babbb, "views.generic.address.shipping.NewShippingAddressesView"))
				if (jexc != 0) {
					break
				}
			} else if jt(jb((jm_compareTo_1__hS(jm_getCommand_0(this), jgetf_INSERT(ShippingAddressTag__uget_commonStrings(this))) == 0))) {
				jm_setName_1__hS(this, jr_literal(&jls_fdd629c89517, "Basic Shipping Address View"))
				if (jexc != 0) {
					break
				}
				jm_setObjectFile_1__hS(this, jr_literal(&jls_b1200edf543a, "views.generic.address.shipping.AddShippingAddressesView"))
				if (jexc != 0) {
					break
				}
			} else if jt(jb((jm_compareTo_1__hS(jm_getCommand_0(this), jgetf_DELETE(ShippingAddressTag__uget_commonStrings(this))) == 0))) {
				jm_setName_1__hS(this, jr_literal(&jls_fdd629c89517, "Basic Shipping Address View"))
				if (jexc != 0) {
					break
				}
				jm_setObjectFile_1__hS(this, jr_literal(&jls_b304a3e32d4e, "views.generic.address.shipping.DeleteShippingAddressesView"))
				if (jexc != 0) {
					break
				}
			} else if jt(jb((jm_compareTo_1__hS(jm_getCommand_0(this), ShippingAddressData__sget_SELECT()) == 0))) {
				jm_setName_1__hS(this, jr_literal(&jls_fdd629c89517, "Basic Shipping Address View"))
				if (jexc != 0) {
					break
				}
				jm_setObjectFile_1__hS(this, jr_literal(&jls_d14a5ee38485, "views.generic.address.shipping.SelectShippingAddressesView"))
				if (jexc != 0) {
					break
				}
			} else if jt(jb((jm_compareTo_1__hS(jm_getCommand_0(this), ShippingAddressData__sget_SETTOBILLINGADDRESS()) == 0))) {
				jm_setName_1__hS(this, jr_literal(&jls_fdd629c89517, "Basic Shipping Address View"))
				if (jexc != 0) {
					break
				}
				jm_setObjectFile_1__hS(this, jr_literal(&jls_221bba0adefa, "views.generic.address.shipping.SetShippingAddressesView"))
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
	if ((jexc != 0) && (jr_catch(jcid_LicensingException))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		AbResponseHandler__s_sendJspTagLicensingRedirect_2__hUU(ShippingAddressTag__uget_pageContext(this), l_e)
		if (jexc != 0) {
			return 0
		}
		return ShippingAddressTag__uget_SKIP_BODY(this)
	} else if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		AbResponseHandler__s_sendJspTagRedirect_2__hUU(ShippingAddressTag__uget_pageContext(this), l_e)
		if (jexc != 0) {
			return 0
		}
		return ShippingAddressTag__uget_SKIP_BODY(this)
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
var jls_fdd629c89517 int64 = 0
var jls_cd2bbf41ea0f int64 = 0
var jls_e496811123cd int64 = 0
var jls_bfb4116babbb int64 = 0
var jls_b1200edf543a int64 = 0
var jls_b304a3e32d4e int64 = 0
var jls_d14a5ee38485 int64 = 0
var jls_221bba0adefa int64 = 0
var jls_c16a3d2490d5 int64 = 0
var jls_c86cc543c8f7 int64 = 0

