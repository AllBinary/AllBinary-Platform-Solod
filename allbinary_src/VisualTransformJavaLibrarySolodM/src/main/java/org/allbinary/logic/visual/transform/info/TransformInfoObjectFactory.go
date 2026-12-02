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
// jpackage org.allbinary.logic.visual.transform.info
// jclass TransformInfoObjectFactory extends Object
// jfield TransformInfoObjectFactory logUtil
var TransformInfoObjectFactory__sinit int64 = 0
var TransformInfoObjectFactory__sv_instance int64 = 0
func TransformInfoObjectFactory__sget_instance() int64 {
	TransformInfoObjectFactory__clinit()
	return TransformInfoObjectFactory__sv_instance
	return 0
}
func TransformInfoObjectFactory__sset_instance(v int64) int64 {
	TransformInfoObjectFactory__clinit()
	TransformInfoObjectFactory__sv_instance = v
	return v
	return 0
}
func TransformInfoObjectFactory__clinit() int64 {
	if (TransformInfoObjectFactory__sinit != 0) {
		return 0
	}
	TransformInfoObjectFactory__sinit = 1
	Object__clinit()
	TransformInfoObjectFactory__sv_instance = TransformInfoObjectFactory__new_0()
	return 0
	return 0
}
func TransformInfoObjectFactory__initFields(this int64) int64 {
	TransformInfoObjectFactory__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func TransformInfoObjectFactory__s_getInstance_0() int64 {
	TransformInfoObjectFactory__clinit()
	return TransformInfoObjectFactory__sget_instance()
	return 0
	return 0
}
func TransformInfoObjectFactory__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	TransformInfoObjectFactory__initFields(this)
	return 0
	return 0
}
func TransformInfoObjectFactory__new_0() int64 {
	TransformInfoObjectFactory__clinit()
	var this int64 = jnew(jcid_TransformInfoObjectFactory, jsize_TransformInfoObjectFactory)
	_ = this
	TransformInfoObjectFactory__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func TransformInfoObjectFactory__m_getInstance_2__pOO(this int64, p_abeClientInformation int64, p_transformInfoInterface int64) int64 {
	var l_abeClientInformation int64 = p_abeClientInformation
	_ = l_abeClientInformation
	var l_transformInfoInterface int64 = p_transformInfoInterface
	_ = l_transformInfoInterface
	for {
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_TAGHELPERFACTORY(LogConfigTypeFactory__s_getInstance_0()))) {
			var l_commonStrings int64 = CommonStrings__s_getInstance_0()
			_ = l_commonStrings
			if (jexc != 0) {
				break
			}
			jm_putF_3__hSOS(TransformInfoObjectFactory__uget_logUtil(this), jr_concat(jr_literal(&jls_3cbd67a52c4c, "Creating View: "), jm_getName_0(l_transformInfoInterface)), this, jgetf_GET_INSTANCE(l_commonStrings))
			if (jexc != 0) {
				break
			}
		}
		var l_params int64 = jr_newArray(1)
		_ = l_params
		if (jexc != 0) {
			break
		}
		var l_classes int64 = jr_newArray(1)
		_ = l_classes
		if (jexc != 0) {
			break
		}
		jr_aset(l_classes, 0, jr_literal(&jls_d185e4376a45, "TransformInfoInterface"))
		if (jexc != 0) {
			break
		}
		jr_aset(l_params, 0, l_transformInfoInterface)
		if (jexc != 0) {
			break
		}
		var l_anyType int64 = jm_getInstance_4__hOSAA(AbeFactory__s_getInstance_0(), l_abeClientInformation, jm_getObjectFile_0(l_transformInfoInterface), l_classes, l_params)
		_ = l_anyType
		if (jexc != 0) {
			break
		}
		if jt(jb((l_anyType == 0))) {
			if jt(jb((l_transformInfoInterface != 0))) {
				var l_stringBuffer int64 = StringMaker__new_0()
				_ = l_stringBuffer
				if (jexc != 0) {
					break
				}
				jm_append_1__hS(l_stringBuffer, jr_literal(&jls_f25ba784d7c0, "\x0aNo Such View Name: "))
				if (jexc != 0) {
					break
				}
				jm_append_1__hS(l_stringBuffer, jm_getName_0(l_transformInfoInterface))
				if (jexc != 0) {
					break
				}
				jm_append_1__hS(l_stringBuffer, jr_literal(&jls_f8cae69641ef, "\x0aNo Such View Object: "))
				if (jexc != 0) {
					break
				}
				jm_append_1__hS(l_stringBuffer, jm_getObjectFile_0(l_transformInfoInterface))
				if (jexc != 0) {
					break
				}
				jthrow(Exception__new_1(jm_toString_0(l_stringBuffer)))
				if (jexc != 0) {
					break
				}
			} else {
				jthrow(Exception__new_1(jr_literal(&jls_d6626a57f5e0, "No Such View Object since transformInfo is null")))
				if (jexc != 0) {
					break
				}
			}
		}
		return l_anyType
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_LicensingException))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		var l_error int64 = jr_literal(&jls_c105339cf9cd, "Failed To Get Instance: ")
		_ = l_error
		if jt(jb((l_transformInfoInterface != 0))) {
			l_error = jr_concat(l_error, jm_getName_0(l_transformInfoInterface))
			if (jexc != 0) {
				return 0
			}
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_TAGHELPERFACTORYERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			var l_commonStrings int64 = CommonStrings__s_getInstance_0()
			_ = l_commonStrings
			if (jexc != 0) {
				return 0
			}
			jm_put_4__hSOSU(TransformInfoObjectFactory__uget_logUtil(this), l_error, this, jgetf_GET_INSTANCE(l_commonStrings), l_e)
			if (jexc != 0) {
				return 0
			}
		}
		jthrow(l_e)
		if (jexc != 0) {
			return 0
		}
	} else if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		var l_error int64 = jr_literal(&jls_c105339cf9cd, "Failed To Get Instance: ")
		_ = l_error
		if jt(jb((l_transformInfoInterface != 0))) {
			l_error = jr_concat(l_error, jm_getName_0(l_transformInfoInterface))
			if (jexc != 0) {
				return 0
			}
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_TAGHELPERFACTORYERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			var l_commonStrings int64 = CommonStrings__s_getInstance_0()
			_ = l_commonStrings
			if (jexc != 0) {
				return 0
			}
			jm_put_4__hSOSU(TransformInfoObjectFactory__uget_logUtil(this), l_error, this, jgetf_GET_INSTANCE(l_commonStrings), l_e)
			if (jexc != 0) {
				return 0
			}
		}
		jthrow(l_e)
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
var jls_3cbd67a52c4c int64 = 0
var jls_d185e4376a45 int64 = 0
var jls_f25ba784d7c0 int64 = 0
var jls_f8cae69641ef int64 = 0
var jls_d6626a57f5e0 int64 = 0
var jls_c105339cf9cd int64 = 0

