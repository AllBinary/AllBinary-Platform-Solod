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
// jclass TaxAddressTag extends StoreValidationTransformTag
var TaxAddressTag__sinit int64 = 0
func TaxAddressTag__clinit() int64 {
	if (TaxAddressTag__sinit != 0) {
		return 0
	}
	TaxAddressTag__sinit = 1
	StoreValidationTransformTag__clinit()
	return 0
	return 0
}
func TaxAddressTag__initFields(this int64) int64 {
	return 0
	return 0
}
func TaxAddressTag__init_0(this int64) int64 {
	StoreValidationTransformTag__init_0(this)
	if (jexc != 0) {
		return 0
	}
	TaxAddressTag__initFields(this)
	return 0
	return 0
}
func TaxAddressTag__new_0() int64 {
	TaxAddressTag__clinit()
	var this int64 = jnew(jcid_TaxAddressTag, jsize_TaxAddressTag)
	_ = this
	TaxAddressTag__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func TaxAddressTag__m_doStartTag_0(this int64) int64 {
	for {
		if jt(jb((jm_getCommand_0(this) != 0))) {
			if jt(jb((jm_compareTo_1__hS(jm_getCommand_0(this), GLOBALS2__sget_VIEW()) == 0))) {
				jm_setName_1__hS(this, jr_literal(&jls_fdd629c89517, "Basic Shipping Address View"))
				if (jexc != 0) {
					break
				}
				jm_setObjectFile_1__hS(this, jr_literal(&jls_7668a99515f4, "views.generic.address.shipping.TaxValidationView"))
				if (jexc != 0) {
					break
				}
			} else if jt(jb((jm_compareTo_1__hS(jm_getCommand_0(this), GLOBALS2__sget_NEW()) == 0))) {
				jm_setName_1__hS(this, jr_literal(&jls_fdd629c89517, "Basic Shipping Address View"))
				if (jexc != 0) {
					break
				}
				jm_setObjectFile_1__hS(this, jr_literal(&jls_74ec2e429991, "views.generic.address.shipping.NewValidationView"))
				if (jexc != 0) {
					break
				}
			} else if jt(jb((jm_compareTo_1__hS(jm_getCommand_0(this), jgetf_INSERT(TaxAddressTag__uget_commonStrings(this))) == 0))) {
				jm_setName_1__hS(this, jr_literal(&jls_fdd629c89517, "Basic Shipping Address View"))
				if (jexc != 0) {
					break
				}
				jm_setObjectFile_1__hS(this, jr_literal(&jls_9040837240e6, "views.generic.address.shipping.AddTaxValidationView"))
				if (jexc != 0) {
					break
				}
			} else if jt(jb((jm_compareTo_1__hS(jm_getCommand_0(this), jgetf_UPDATE(TaxAddressTag__uget_commonStrings(this))) == 0))) {
				jm_setName_1__hS(this, jr_literal(&jls_fdd629c89517, "Basic Shipping Address View"))
				if (jexc != 0) {
					break
				}
				jm_setObjectFile_1__hS(this, jr_literal(&jls_16cfeb6217a2, "views.generic.address.shipping.UpdateTaxValidationView"))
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
		AbResponseHandler__s_sendJspTagLicensingRedirect_2__hUU(TaxAddressTag__uget_pageContext(this), l_e)
		if (jexc != 0) {
			return 0
		}
		return TaxAddressTag__uget_SKIP_BODY(this)
	} else if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		AbResponseHandler__s_sendJspTagRedirect_2__hUU(TaxAddressTag__uget_pageContext(this), l_e)
		if (jexc != 0) {
			return 0
		}
		return TaxAddressTag__uget_SKIP_BODY(this)
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
var jls_fdd629c89517 int64 = 0
var jls_7668a99515f4 int64 = 0
var jls_74ec2e429991 int64 = 0
var jls_9040837240e6 int64 = 0
var jls_16cfeb6217a2 int64 = 0
var jls_c16a3d2490d5 int64 = 0
var jls_c86cc543c8f7 int64 = 0

