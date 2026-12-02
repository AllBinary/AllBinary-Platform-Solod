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
// jpackage org.allbinary.business.user.commerce.inventory.item.download
// jclass DownloadableItemValidation extends Validation
// jfield DownloadableItemValidation logUtil downloadableItem
var DownloadableItemValidation__sinit int64 = 0
func DownloadableItemValidation__clinit() int64 {
	if (DownloadableItemValidation__sinit != 0) {
		return 0
	}
	DownloadableItemValidation__sinit = 1
	Validation__clinit()
	return 0
	return 0
}
func DownloadableItemValidation__initFields(this int64) int64 {
	DownloadableItemValidation__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func DownloadableItemValidation__init_1(this int64, p_downloadableItem int64) int64 {
	var l_downloadableItem int64 = p_downloadableItem
	_ = l_downloadableItem
	Validation__init_0(this)
	if (jexc != 0) {
		return 0
	}
	DownloadableItemValidation__initFields(this)
	DownloadableItemValidation__uset_downloadableItem(this, l_downloadableItem)
	return 0
	return 0
}
func DownloadableItemValidation__new_1(p_downloadableItem int64) int64 {
	DownloadableItemValidation__clinit()
	var this int64 = jnew(jcid_DownloadableItemValidation, jsize_DownloadableItemValidation)
	_ = this
	DownloadableItemValidation__init_1(this, p_downloadableItem)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func DownloadableItemValidation__m_isValid_0(this int64) int64 {
	for {
		if jt(jb((jt(jb((jt(jb((jm_getId_0(DownloadableItemValidation__uget_downloadableItem(this)) == 0))) || jt(jb((jm_length_0(jm_getId_0(DownloadableItemValidation__uget_downloadableItem(this))) < 1)))))) || jt(jb((jm_length_0(jm_getId_0(DownloadableItemValidation__uget_downloadableItem(this))) > AbSqlData__sget_MAXNUM())))))) {
			return 0
		}
		if jt(jb((jt(jb((jm_getId_0(DownloadableItemValidation__uget_downloadableItem(this)) != 0))) && jt(jnot(jm_isNumber_1__hS(StringValidationUtil__s_getInstance_0(), jm_getId_0(DownloadableItemValidation__uget_downloadableItem(this)))))))) {
			return 0
		}
		if jt(jb((jt(jb((jt(jb((jm_getSystem_0(DownloadableItemValidation__uget_downloadableItem(this)) == 0))) || jt(jb((jm_length_0(jm_getSystem_0(DownloadableItemValidation__uget_downloadableItem(this))) < 1)))))) || jt(jb((jm_length_0(jm_getSystem_0(DownloadableItemValidation__uget_downloadableItem(this))) > AbSqlData__sget_MAXSTRING())))))) {
			return 0
		}
		if jt(jb((jt(jb((jt(jb((jm_getPlatform_0(DownloadableItemValidation__uget_downloadableItem(this)) == 0))) || jt(jb((jm_length_0(jm_getPlatform_0(DownloadableItemValidation__uget_downloadableItem(this))) < 1)))))) || jt(jb((jm_length_0(jm_getPlatform_0(DownloadableItemValidation__uget_downloadableItem(this))) > AbSqlData__sget_MAXSTRING())))))) {
			return 0
		}
		if jt(jb((jt(jb((jt(jb((jm_getSpecialName_0(DownloadableItemValidation__uget_downloadableItem(this)) == 0))) || jt(jb((jm_length_0(jm_getSpecialName_0(DownloadableItemValidation__uget_downloadableItem(this))) < 0)))))) || jt(jb((jm_length_0(jm_getSpecialName_0(DownloadableItemValidation__uget_downloadableItem(this))) > AbSqlData__sget_MAXSTRING())))))) {
			return 0
		}
		if jt(jb((jt(jb((jt(jb((jm_getVersion_0(DownloadableItemValidation__uget_downloadableItem(this)) == 0))) || jt(jb((jm_length_0(jm_getVersion_0(DownloadableItemValidation__uget_downloadableItem(this))) < 1)))))) || jt(jb((jm_length_0(jm_getVersion_0(DownloadableItemValidation__uget_downloadableItem(this))) > AbSqlData__sget_MAXSTRING())))))) {
			return 0
		}
		if jt(jb((jt(jb((jt(jb((jm_getChanges_0(DownloadableItemValidation__uget_downloadableItem(this)) == 0))) || jt(jb((jm_length_0(jm_getChanges_0(DownloadableItemValidation__uget_downloadableItem(this))) < 1)))))) || jt(jb((jm_length_0(jm_getChanges_0(DownloadableItemValidation__uget_downloadableItem(this))) > AbSqlData__sget_MAXBLOB())))))) {
			return 0
		}
		if jt(jb((jm_getSize_0(DownloadableItemValidation__uget_downloadableItem(this)) == 0))) {
			return 0
		} else {
			var l_size int64 = jm_toString_0(jm_getSize_0(DownloadableItemValidation__uget_downloadableItem(this)))
			_ = l_size
			if (jexc != 0) {
				break
			}
			if jt(jb((jt(jb((jm_length_0(l_size) < 1))) || jt(jb((jm_length_0(l_size) > AbSqlData__sget_MAXNUM())))))) {
				return 0
			}
		}
		if jt(jb((jm_getValidTime_0(DownloadableItemValidation__uget_downloadableItem(this)) == 0))) {
			return 0
		} else {
			var l_size int64 = jm_toString_0(jm_getValidTime_0(DownloadableItemValidation__uget_downloadableItem(this)))
			_ = l_size
			if (jexc != 0) {
				break
			}
			if jt(jb((jt(jb((jm_length_0(l_size) < 1))) || jt(jb((jm_length_0(l_size) > AbSqlData__sget_MAXNUM())))))) {
				return 0
			}
		}
		if jt(jb((jm_getRetries_0(DownloadableItemValidation__uget_downloadableItem(this)) == 0))) {
			return 0
		} else {
			var l_size int64 = jm_toString_0(jm_getRetries_0(DownloadableItemValidation__uget_downloadableItem(this)))
			_ = l_size
			if (jexc != 0) {
				break
			}
			if jt(jb((jt(jb((jm_length_0(l_size) < 1))) || jt(jb((jm_length_0(l_size) > AbSqlData__sget_MAXNUM())))))) {
				return 0
			}
		}
		return 1
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGSERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(DownloadableItemValidation__uget_logUtil(this), jr_literal(&jls_802081ef9e75, "Failed to validate form"), this, jgetf_IS_VALID(DownloadableItemValidation__uget_commonStrings(this)), l_e)
			if (jexc != 0) {
				return 0
			}
		}
		return 0
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func DownloadableItemValidation__m_validationInfo_0(this int64) int64 {
	for {
		var l_stringBuffer int64 = StringMaker__new_0()
		_ = l_stringBuffer
		if (jexc != 0) {
			break
		}
		if jt(jb((jt(jb((jt(jb((jm_getId_0(DownloadableItemValidation__uget_downloadableItem(this)) == 0))) || jt(jb((jm_length_0(jm_getId_0(DownloadableItemValidation__uget_downloadableItem(this))) < 1)))))) || jt(jb((jm_length_0(jm_getId_0(DownloadableItemValidation__uget_downloadableItem(this))) > AbSqlData__sget_MAXNUM())))))) {
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_ab68ba5fa405, "Id is invalid. Must be number < "))
			if (jexc != 0) {
				break
			}
			jm_appendint_1__hI(l_stringBuffer, AbSqlData__sget_MAXNUM())
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_8370dd49def3, " and > 0 digits.<br/>"))
			if (jexc != 0) {
				break
			}
		}
		if jt(jb((jt(jb((jm_getId_0(DownloadableItemValidation__uget_downloadableItem(this)) != 0))) && jt(jnot(jm_isNumber_1__hS(StringValidationUtil__s_getInstance_0(), jm_getId_0(DownloadableItemValidation__uget_downloadableItem(this)))))))) {
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_8370a63b8707, "Id is invalid. Must be > 0.<br/>"))
			if (jexc != 0) {
				break
			}
		}
		if jt(jb((jt(jb((jt(jb((jm_getSystem_0(DownloadableItemValidation__uget_downloadableItem(this)) == 0))) || jt(jb((jm_length_0(jm_getSystem_0(DownloadableItemValidation__uget_downloadableItem(this))) < 1)))))) || jt(jb((jm_length_0(jm_getSystem_0(DownloadableItemValidation__uget_downloadableItem(this))) > AbSqlData__sget_MAXSTRING())))))) {
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_ce745fe00f6e, "System value is invalid. Must be < "))
			if (jexc != 0) {
				break
			}
			jm_appendint_1__hI(l_stringBuffer, AbSqlData__sget_MAXSTRING())
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_4e6af3ed09d6, " and > 0 characters long.<br/>"))
			if (jexc != 0) {
				break
			}
		}
		if jt(jb((jt(jb((jt(jb((jm_getPlatform_0(DownloadableItemValidation__uget_downloadableItem(this)) == 0))) || jt(jb((jm_length_0(jm_getPlatform_0(DownloadableItemValidation__uget_downloadableItem(this))) < 1)))))) || jt(jb((jm_length_0(jm_getPlatform_0(DownloadableItemValidation__uget_downloadableItem(this))) > AbSqlData__sget_MAXSTRING())))))) {
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_29d4302e72a1, "Platform value is invalid. Must be < "))
			if (jexc != 0) {
				break
			}
			jm_appendint_1__hI(l_stringBuffer, AbSqlData__sget_MAXSTRING())
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_4e6af3ed09d6, " and > 0 characters long.<br/>"))
			if (jexc != 0) {
				break
			}
		}
		if jt(jb((jt(jb((jt(jb((jm_getSpecialName_0(DownloadableItemValidation__uget_downloadableItem(this)) == 0))) || jt(jb((jm_length_0(jm_getSpecialName_0(DownloadableItemValidation__uget_downloadableItem(this))) < 0)))))) || jt(jb((jm_length_0(jm_getSpecialName_0(DownloadableItemValidation__uget_downloadableItem(this))) > AbSqlData__sget_MAXSTRING())))))) {
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_e9eb105e3995, "Special Name value is invalid. Must be < "))
			if (jexc != 0) {
				break
			}
			jm_appendint_1__hI(l_stringBuffer, AbSqlData__sget_MAXSTRING())
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_4e6af3ed09d6, " and > 0 characters long.<br/>"))
			if (jexc != 0) {
				break
			}
		}
		if jt(jb((jt(jb((jt(jb((jm_getVersion_0(DownloadableItemValidation__uget_downloadableItem(this)) == 0))) || jt(jb((jm_length_0(jm_getVersion_0(DownloadableItemValidation__uget_downloadableItem(this))) < 1)))))) || jt(jb((jm_length_0(jm_getVersion_0(DownloadableItemValidation__uget_downloadableItem(this))) > AbSqlData__sget_MAXSTRING())))))) {
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_7e581bdd1d7d, "Version value is invalid. Must be < "))
			if (jexc != 0) {
				break
			}
			jm_appendint_1__hI(l_stringBuffer, AbSqlData__sget_MAXSTRING())
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_4e6af3ed09d6, " and > 0 characters long.<br/>"))
			if (jexc != 0) {
				break
			}
		}
		if jt(jb((jt(jb((jt(jb((jm_getChanges_0(DownloadableItemValidation__uget_downloadableItem(this)) == 0))) || jt(jb((jm_length_0(jm_getChanges_0(DownloadableItemValidation__uget_downloadableItem(this))) < 0)))))) || jt(jb((jm_length_0(jm_getChanges_0(DownloadableItemValidation__uget_downloadableItem(this))) > AbSqlData__sget_MAXBLOB())))))) {
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_f995968eb225, "Changes value is invalid. Must be < "))
			if (jexc != 0) {
				break
			}
			jm_appendint_1__hI(l_stringBuffer, AbSqlData__sget_MAXBLOB())
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_91a7a8682bc3, " and >= 0 characters long.<br/>"))
			if (jexc != 0) {
				break
			}
		}
		if jt(jb((jm_getSize_0(DownloadableItemValidation__uget_downloadableItem(this)) == 0))) {
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_5ce7b1366514, "File Size is null"))
			if (jexc != 0) {
				break
			}
		} else {
			var l_size int64 = jm_toString_0(jm_getSize_0(DownloadableItemValidation__uget_downloadableItem(this)))
			_ = l_size
			if (jexc != 0) {
				break
			}
			if jt(jb((jt(jb((jm_length_0(l_size) < 1))) || jt(jb((jm_length_0(l_size) > AbSqlData__sget_MAXNUM())))))) {
				jm_append_1__hS(l_stringBuffer, jr_literal(&jls_d0a4fb25b6d4, "File Size is invalid. Must be number < "))
				if (jexc != 0) {
					break
				}
				jm_appendint_1__hI(l_stringBuffer, AbSqlData__sget_MAXNUM())
				if (jexc != 0) {
					break
				}
				jm_append_1__hS(l_stringBuffer, jr_literal(&jls_8370dd49def3, " and > 0 digits.<br/>"))
				if (jexc != 0) {
					break
				}
			}
		}
		if jt(jb((jm_getValidTime_0(DownloadableItemValidation__uget_downloadableItem(this)) == 0))) {
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_b7c1bd166b52, "Valid Time is null"))
			if (jexc != 0) {
				break
			}
		} else {
			var l_size int64 = jm_toString_0(jm_getValidTime_0(DownloadableItemValidation__uget_downloadableItem(this)))
			_ = l_size
			if (jexc != 0) {
				break
			}
			if jt(jb((jt(jb((jm_length_0(l_size) < 1))) || jt(jb((jm_length_0(l_size) > AbSqlData__sget_MAXNUM())))))) {
				jm_append_1__hS(l_stringBuffer, jr_literal(&jls_92fe5eba53b7, "Valid Time is invalid. Must be number < "))
				if (jexc != 0) {
					break
				}
				jm_appendint_1__hI(l_stringBuffer, AbSqlData__sget_MAXNUM())
				if (jexc != 0) {
					break
				}
				jm_append_1__hS(l_stringBuffer, jr_literal(&jls_8370dd49def3, " and > 0 digits.<br/>"))
				if (jexc != 0) {
					break
				}
			}
		}
		if jt(jb((jm_getRetries_0(DownloadableItemValidation__uget_downloadableItem(this)) == 0))) {
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_c626471cb95e, "Retries is null"))
			if (jexc != 0) {
				break
			}
		} else {
			var l_size int64 = jm_toString_0(jm_getRetries_0(DownloadableItemValidation__uget_downloadableItem(this)))
			_ = l_size
			if (jexc != 0) {
				break
			}
			if jt(jb((jt(jb((jm_length_0(l_size) < 1))) || jt(jb((jm_length_0(l_size) > AbSqlData__sget_MAXNUM())))))) {
				jm_append_1__hS(l_stringBuffer, jr_literal(&jls_f2f19407ccc0, "Retries is invalid. Must be number < "))
				if (jexc != 0) {
					break
				}
				jm_appendint_1__hI(l_stringBuffer, AbSqlData__sget_MAXNUM())
				if (jexc != 0) {
					break
				}
				jm_append_1__hS(l_stringBuffer, jr_literal(&jls_8370dd49def3, " and > 0 digits.<br/>"))
				if (jexc != 0) {
					break
				}
			}
		}
		return jm_toString_0(l_stringBuffer)
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGSERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(DownloadableItemValidation__uget_logUtil(this), jr_literal(&jls_326bcf2ce63a, "Failed to generate validation error info"), this, jr_literal(&jls_e90de8618f5a, "validationInfo()"), l_e)
			if (jexc != 0) {
				return 0
			}
		}
		return jr_literal(&jls_fe2bbede6208, "Error Validating Form")
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func DownloadableItemValidation__m_toValidationInfoDoc_0(this int64) int64 {
	return 0
	return 0
	return 0
}
func DownloadableItemValidation__m_toValidationInfoNode_1__pO(this int64, p_document int64) int64 {
	var l_document int64 = p_document
	_ = l_document
	return 0
	return 0
	return 0
}
var jls_802081ef9e75 int64 = 0
var jls_ab68ba5fa405 int64 = 0
var jls_8370dd49def3 int64 = 0
var jls_8370a63b8707 int64 = 0
var jls_ce745fe00f6e int64 = 0
var jls_4e6af3ed09d6 int64 = 0
var jls_29d4302e72a1 int64 = 0
var jls_e9eb105e3995 int64 = 0
var jls_7e581bdd1d7d int64 = 0
var jls_f995968eb225 int64 = 0
var jls_91a7a8682bc3 int64 = 0
var jls_5ce7b1366514 int64 = 0
var jls_d0a4fb25b6d4 int64 = 0
var jls_b7c1bd166b52 int64 = 0
var jls_92fe5eba53b7 int64 = 0
var jls_c626471cb95e int64 = 0
var jls_f2f19407ccc0 int64 = 0
var jls_326bcf2ce63a int64 = 0
var jls_e90de8618f5a int64 = 0
var jls_fe2bbede6208 int64 = 0

