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
// jpackage org.allbinary.business.user.commerce.inventory.item
// jclass BasicItemValidation extends Validation
// jfield BasicItemValidation logUtil MAXWEIGHT MAXPRICE itemInterface
var BasicItemValidation__sinit int64 = 0
func BasicItemValidation__clinit() int64 {
	if (BasicItemValidation__sinit != 0) {
		return 0
	}
	BasicItemValidation__sinit = 1
	Validation__clinit()
	return 0
	return 0
}
func BasicItemValidation__initFields(this int64) int64 {
	BasicItemValidation__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	BasicItemValidation__uset_MAXWEIGHT(this, 14)
	if (jexc != 0) {
		return 0
	}
	BasicItemValidation__uset_MAXPRICE(this, 14)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func BasicItemValidation__init_1(this int64, p_itemInterface int64) int64 {
	var l_itemInterface int64 = p_itemInterface
	_ = l_itemInterface
	Validation__init_0(this)
	if (jexc != 0) {
		return 0
	}
	BasicItemValidation__initFields(this)
	BasicItemValidation__uset_itemInterface(this, l_itemInterface)
	return 0
	return 0
}
func BasicItemValidation__new_1(p_itemInterface int64) int64 {
	BasicItemValidation__clinit()
	var this int64 = jnew(jcid_BasicItemValidation, jsize_BasicItemValidation)
	_ = this
	BasicItemValidation__init_1(this, p_itemInterface)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func BasicItemValidation__m_isValid_0(this int64) int64 {
	for {
		if jt(jb((jt(jb((jt(jb((jm_getId_0(BasicItemValidation__uget_itemInterface(this)) == 0))) || jt(jb((jm_length_0(jm_getId_0(BasicItemValidation__uget_itemInterface(this))) < 1)))))) || jt(jb((jm_length_0(jm_getId_0(BasicItemValidation__uget_itemInterface(this))) > AbSqlData__sget_MAXNUM())))))) {
			return 0
		}
		var l_stringValidationUtil int64 = StringValidationUtil__s_getInstance_0()
		_ = l_stringValidationUtil
		if (jexc != 0) {
			break
		}
		if jt(jb((jt(jb((jm_getId_0(BasicItemValidation__uget_itemInterface(this)) != 0))) && jt(jnot(jm_isNumber_1__hS(l_stringValidationUtil, jm_getId_0(BasicItemValidation__uget_itemInterface(this)))))))) {
			return 0
		}
		if jt(jb((jt(jb((jt(jb((jm_getNumber_0(BasicItemValidation__uget_itemInterface(this)) == 0))) || jt(jb((jm_length_0(jm_getNumber_0(BasicItemValidation__uget_itemInterface(this))) < 1)))))) || jt(jb((jm_length_0(jm_getNumber_0(BasicItemValidation__uget_itemInterface(this))) > AbSqlData__sget_MAXNUM())))))) {
			return 0
		}
		if jt(jb((jt(jb((jm_getNumber_0(BasicItemValidation__uget_itemInterface(this)) != 0))) && jt(jnot(jm_isNumber_1__hS(l_stringValidationUtil, jm_getNumber_0(BasicItemValidation__uget_itemInterface(this)))))))) {
			return 0
		}
		if jt(jb((jt(jb((jt(jb((jm_getInBaskets_0(BasicItemValidation__uget_itemInterface(this)) == 0))) || jt(jb((jm_length_0(jm_getInBaskets_0(BasicItemValidation__uget_itemInterface(this))) < 1)))))) || jt(jb((jm_length_0(jm_getInBaskets_0(BasicItemValidation__uget_itemInterface(this))) > AbSqlData__sget_MAXNUM())))))) {
			return 0
		}
		if jt(jb((jt(jb((jm_getInBaskets_0(BasicItemValidation__uget_itemInterface(this)) != 0))) && jt(jnot(jm_isNumber_1__hS(l_stringValidationUtil, jm_getInBaskets_0(BasicItemValidation__uget_itemInterface(this)))))))) {
			return 0
		}
		if jt(jb((jt(jb((jt(jb((jm_getWeight_0(BasicItemValidation__uget_itemInterface(this)) == 0))) || jt(jb((jm_length_0(jm_getWeight_0(BasicItemValidation__uget_itemInterface(this))) < 1)))))) || jt(jb((jm_length_0(jm_getWeight_0(BasicItemValidation__uget_itemInterface(this))) > BasicItemValidation__uget_MAXWEIGHT(this))))))) {
			return 0
		}
		if jt(jb((jt(jb((jm_getWeight_0(BasicItemValidation__uget_itemInterface(this)) != 0))) && jt(jnot(jm_isNumber_1__hS(l_stringValidationUtil, jm_getWeight_0(BasicItemValidation__uget_itemInterface(this)))))))) {
			return 0
		}
		if jt(jb((jt(jb((jt(jb((jm_getEnabled_0(BasicItemValidation__uget_itemInterface(this)) == 0))) || jt(jb((jm_length_0(jm_getEnabled_0(BasicItemValidation__uget_itemInterface(this))) < 1)))))) || jt(jb((jm_length_0(jm_getEnabled_0(BasicItemValidation__uget_itemInterface(this))) > AbSqlData__sget_MAXSTRING())))))) {
			return 0
		}
		if jt(jb((jt(jb((jt(jb((jm_getNewOrUsed_0(BasicItemValidation__uget_itemInterface(this)) == 0))) || jt(jb((jm_length_0(jm_getNewOrUsed_0(BasicItemValidation__uget_itemInterface(this))) < 1)))))) || jt(jb((jm_length_0(jm_getNewOrUsed_0(BasicItemValidation__uget_itemInterface(this))) > AbSqlData__sget_MAXSTRING())))))) {
			return 0
		}
		if jt(jb((jt(jb((jt(jb((jm_getSummary_0(BasicItemValidation__uget_itemInterface(this)) == 0))) || jt(jb((jm_length_0(jm_getSummary_0(BasicItemValidation__uget_itemInterface(this))) < 1)))))) || jt(jb((jm_length_0(jm_getSummary_0(BasicItemValidation__uget_itemInterface(this))) > AbSqlData__sget_MAXSTRING())))))) {
			return 0
		}
		if jt(jb((jt(jb((jt(jb((jm_getDescription_0(BasicItemValidation__uget_itemInterface(this)) == 0))) || jt(jb((jm_length_0(jm_getDescription_0(BasicItemValidation__uget_itemInterface(this))) < 1)))))) || jt(jb((jm_length_0(jm_getDescription_0(BasicItemValidation__uget_itemInterface(this))) > AbSqlData__sget_MAXBLOB())))))) {
			return 0
		}
		if jt(jb((jt(jb((jt(jb((jm_getKeywords_0(BasicItemValidation__uget_itemInterface(this)) == 0))) || jt(jb((jm_length_0(jm_getKeywords_0(BasicItemValidation__uget_itemInterface(this))) < 1)))))) || jt(jb((jm_length_0(jm_getKeywords_0(BasicItemValidation__uget_itemInterface(this))) > AbSqlData__sget_MAXSTRING())))))) {
			return 0
		}
		if jt(jb((jt(jb((jt(jb((jm_getCategory_0(BasicItemValidation__uget_itemInterface(this)) == 0))) || jt(jb((jm_length_0(jm_getCategory_0(BasicItemValidation__uget_itemInterface(this))) < 1)))))) || jt(jb((jm_length_0(jm_getCategory_0(BasicItemValidation__uget_itemInterface(this))) > AbSqlData__sget_MAXSTRING())))))) {
			return 0
		}
		if jt(jb((jt(jb((jt(jb((jm_getType_0(BasicItemValidation__uget_itemInterface(this)) == 0))) || jt(jb((jm_length_0(jm_getType_0(BasicItemValidation__uget_itemInterface(this))) < 1)))))) || jt(jb((jm_length_0(jm_getType_0(BasicItemValidation__uget_itemInterface(this))) > AbSqlData__sget_MAXSTRING())))))) {
			return 0
		}
		if jt(jb((jt(jb((jm_getPrice_0(BasicItemValidation__uget_itemInterface(this)) == 0))) || jt(jnot(jm_isValid_0(jm_getPrice_0(BasicItemValidation__uget_itemInterface(this)))))))) {
			return 0
		}
		if jt(jb((jt(jb((jt(jb((jm_getCustoms_0(BasicItemValidation__uget_itemInterface(this)) == 0))) || jt(jb((jm_length_0(jm_getCustoms_0(BasicItemValidation__uget_itemInterface(this))) < 1)))))) || jt(jb((jm_length_0(jm_getCustoms_0(BasicItemValidation__uget_itemInterface(this))) > AbSqlData__sget_MAXNUM())))))) {
			return 0
		}
		if jt(jb((jt(jb((jt(jb((jm_getDownloads_0(BasicItemValidation__uget_itemInterface(this)) == 0))) || jt(jb((jm_length_0(jm_getDownloads_0(BasicItemValidation__uget_itemInterface(this))) < 1)))))) || jt(jb((jm_length_0(jm_getDownloads_0(BasicItemValidation__uget_itemInterface(this))) > AbSqlData__sget_MAXNUM())))))) {
			return 0
		}
		if jt(jb((jt(jb((jt(jb((jm_getGroups_0(BasicItemValidation__uget_itemInterface(this)) == 0))) || jt(jb((jm_length_0(jm_getGroups_0(BasicItemValidation__uget_itemInterface(this))) < 1)))))) || jt(jb((jm_length_0(jm_getGroups_0(BasicItemValidation__uget_itemInterface(this))) > AbSqlData__sget_MAXNUM())))))) {
			return 0
		}
		if jt(jb((jt(jb((jt(jb((jm_getOptions_0(BasicItemValidation__uget_itemInterface(this)) == 0))) || jt(jb((jm_length_0(jm_getOptions_0(BasicItemValidation__uget_itemInterface(this))) < 1)))))) || jt(jb((jm_length_0(jm_getOptions_0(BasicItemValidation__uget_itemInterface(this))) > AbSqlData__sget_MAXNUM())))))) {
			return 0
		}
		if jt(jb((jt(jb((jt(jb((jm_getPermissions_0(BasicItemValidation__uget_itemInterface(this)) == 0))) || jt(jb((jm_length_0(jm_getPermissions_0(BasicItemValidation__uget_itemInterface(this))) < 1)))))) || jt(jb((jm_length_0(jm_getPermissions_0(BasicItemValidation__uget_itemInterface(this))) > AbSqlData__sget_MAXNUM())))))) {
			return 0
		}
		if jt(jb((jt(jb((jt(jb((jm_getSpecials_0(BasicItemValidation__uget_itemInterface(this)) == 0))) || jt(jb((jm_length_0(jm_getSpecials_0(BasicItemValidation__uget_itemInterface(this))) < 1)))))) || jt(jb((jm_length_0(jm_getSpecials_0(BasicItemValidation__uget_itemInterface(this))) > AbSqlData__sget_MAXNUM())))))) {
			return 0
		}
		return 1
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGSERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(BasicItemValidation__uget_logUtil(this), jr_literal(&jls_802081ef9e75, "Failed to validate form"), this, jgetf_IS_VALID(BasicItemValidation__uget_commonStrings(this)), l_e)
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
func BasicItemValidation__m_validationInfo_0(this int64) int64 {
	for {
		var l_stringBuffer int64 = StringMaker__new_0()
		_ = l_stringBuffer
		if (jexc != 0) {
			break
		}
		if jt(jb((jt(jb((jt(jb((jm_getId_0(BasicItemValidation__uget_itemInterface(this)) == 0))) || jt(jb((jm_length_0(jm_getId_0(BasicItemValidation__uget_itemInterface(this))) < 1)))))) || jt(jb((jm_length_0(jm_getId_0(BasicItemValidation__uget_itemInterface(this))) > AbSqlData__sget_MAXNUM())))))) {
			jm_append_1__hS(l_stringBuffer, jr_concat(jr_concat(jr_literal(&jls_ab68ba5fa405, "Id is invalid. Must be number < "), jr_strOfLong(AbSqlData__sget_MAXNUM())), jr_literal(&jls_c2ded7c72896, " and > 0 digits.<br />")))
			if (jexc != 0) {
				break
			}
		}
		var l_stringValidationUtil int64 = StringValidationUtil__s_getInstance_0()
		_ = l_stringValidationUtil
		if (jexc != 0) {
			break
		}
		if jt(jb((jt(jb((jm_getId_0(BasicItemValidation__uget_itemInterface(this)) != 0))) && jt(jnot(jm_isNumber_1__hS(l_stringValidationUtil, jm_getId_0(BasicItemValidation__uget_itemInterface(this)))))))) {
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_3464f232c680, "Id is invalid. Must be > 0.<br />"))
			if (jexc != 0) {
				break
			}
		}
		if jt(jb((jt(jb((jt(jb((jm_getNumber_0(BasicItemValidation__uget_itemInterface(this)) == 0))) || jt(jb((jm_length_0(jm_getNumber_0(BasicItemValidation__uget_itemInterface(this))) < 1)))))) || jt(jb((jm_length_0(jm_getNumber_0(BasicItemValidation__uget_itemInterface(this))) > AbSqlData__sget_MAXNUM())))))) {
			jm_append_1__hS(l_stringBuffer, jr_concat(jr_concat(jr_literal(&jls_254ecf30fd8e, "Number of items is invalid. Must be number < "), jr_strOfLong(AbSqlData__sget_MAXNUM())), jr_literal(&jls_c2ded7c72896, " and > 0 digits.<br />")))
			if (jexc != 0) {
				break
			}
		}
		if jt(jb((jt(jb((jm_getNumber_0(BasicItemValidation__uget_itemInterface(this)) != 0))) && jt(jnot(jm_isNumber_1__hS(l_stringValidationUtil, jm_getNumber_0(BasicItemValidation__uget_itemInterface(this)))))))) {
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_c08350f2b579, "Number of items value is not a valid number.<br />"))
			if (jexc != 0) {
				break
			}
		}
		if jt(jb((jt(jb((jt(jb((jm_getInBaskets_0(BasicItemValidation__uget_itemInterface(this)) == 0))) || jt(jb((jm_length_0(jm_getInBaskets_0(BasicItemValidation__uget_itemInterface(this))) < 1)))))) || jt(jb((jm_length_0(jm_getInBaskets_0(BasicItemValidation__uget_itemInterface(this))) > AbSqlData__sget_MAXNUM())))))) {
			jm_append_1__hS(l_stringBuffer, jr_concat(jr_concat(jr_literal(&jls_a7f155147b6a, "Number in baskets is invalid. Must be < "), jr_strOfLong(AbSqlData__sget_MAXNUM())), jr_literal(&jls_c2ded7c72896, " and > 0 digits.<br />")))
			if (jexc != 0) {
				break
			}
		}
		if jt(jb((jt(jb((jm_getInBaskets_0(BasicItemValidation__uget_itemInterface(this)) != 0))) && jt(jnot(jm_isNumber_1__hS(l_stringValidationUtil, jm_getInBaskets_0(BasicItemValidation__uget_itemInterface(this)))))))) {
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_ec8f0fba7951, "In Baskets value is not a valid number.<br />"))
			if (jexc != 0) {
				break
			}
		}
		if jt(jb((jt(jb((jt(jb((jm_getWeight_0(BasicItemValidation__uget_itemInterface(this)) == 0))) || jt(jb((jm_length_0(jm_getWeight_0(BasicItemValidation__uget_itemInterface(this))) < 1)))))) || jt(jb((jm_length_0(jm_getWeight_0(BasicItemValidation__uget_itemInterface(this))) > BasicItemValidation__uget_MAXWEIGHT(this))))))) {
			jm_append_1__hS(l_stringBuffer, jr_concat(jr_concat(jr_literal(&jls_1570490327fd, "Weight value is invalid. Must be < "), jr_strOfLong(BasicItemValidation__uget_MAXWEIGHT(this))), jr_literal(&jls_c2ded7c72896, " and > 0 digits.<br />")))
			if (jexc != 0) {
				break
			}
		}
		if jt(jb((jt(jb((jm_getWeight_0(BasicItemValidation__uget_itemInterface(this)) != 0))) && jt(jnot(jm_isNumber_1__hS(l_stringValidationUtil, jm_getWeight_0(BasicItemValidation__uget_itemInterface(this)))))))) {
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_636603559eb6, "Weight value is not a valid number.<br />"))
			if (jexc != 0) {
				break
			}
		}
		if jt(jb((jt(jb((jt(jb((jm_getEnabled_0(BasicItemValidation__uget_itemInterface(this)) == 0))) || jt(jb((jm_length_0(jm_getEnabled_0(BasicItemValidation__uget_itemInterface(this))) < 1)))))) || jt(jb((jm_length_0(jm_getEnabled_0(BasicItemValidation__uget_itemInterface(this))) > AbSqlData__sget_MAXSTRING())))))) {
			jm_append_1__hS(l_stringBuffer, jr_concat(jr_concat(jr_literal(&jls_b3ba1d302061, "For Sale value is invalid. Must be < "), jr_strOfLong(AbSqlData__sget_MAXSTRING())), jr_literal(&jls_4e4fd38955c2, " and > 0 characters long.<br />")))
			if (jexc != 0) {
				break
			}
		}
		if jt(jb((jt(jb((jt(jb((jm_getNewOrUsed_0(BasicItemValidation__uget_itemInterface(this)) == 0))) || jt(jb((jm_length_0(jm_getNewOrUsed_0(BasicItemValidation__uget_itemInterface(this))) < 1)))))) || jt(jb((jm_length_0(jm_getNewOrUsed_0(BasicItemValidation__uget_itemInterface(this))) > AbSqlData__sget_MAXSTRING())))))) {
			jm_append_1__hS(l_stringBuffer, jr_concat(jr_concat(jr_literal(&jls_13db1f658f0c, "New Or Used value is invalid. Must be < "), jr_strOfLong(AbSqlData__sget_MAXSTRING())), jr_literal(&jls_4e4fd38955c2, " and > 0 characters long.<br />")))
			if (jexc != 0) {
				break
			}
		}
		if jt(jb((jt(jb((jt(jb((jm_getSummary_0(BasicItemValidation__uget_itemInterface(this)) == 0))) || jt(jb((jm_length_0(jm_getSummary_0(BasicItemValidation__uget_itemInterface(this))) < 1)))))) || jt(jb((jm_length_0(jm_getSummary_0(BasicItemValidation__uget_itemInterface(this))) > AbSqlData__sget_MAXSTRING())))))) {
			jm_append_1__hS(l_stringBuffer, jr_concat(jr_concat(jr_literal(&jls_6a3b5f4195c6, "Summary value is invalid. Must be < "), jr_strOfLong(AbSqlData__sget_MAXSTRING())), jr_literal(&jls_4e4fd38955c2, " and > 0 characters long.<br />")))
			if (jexc != 0) {
				break
			}
		}
		if jt(jb((jt(jb((jt(jb((jm_getDescription_0(BasicItemValidation__uget_itemInterface(this)) == 0))) || jt(jb((jm_length_0(jm_getDescription_0(BasicItemValidation__uget_itemInterface(this))) < 1)))))) || jt(jb((jm_length_0(jm_getDescription_0(BasicItemValidation__uget_itemInterface(this))) > AbSqlData__sget_MAXBLOB())))))) {
			jm_append_1__hS(l_stringBuffer, jr_concat(jr_concat(jr_literal(&jls_8c3976b06abe, "Description value is invalid. Must be < "), jr_strOfLong(AbSqlData__sget_MAXBLOB())), jr_literal(&jls_4e4fd38955c2, " and > 0 characters long.<br />")))
			if (jexc != 0) {
				break
			}
		}
		if jt(jb((jt(jb((jt(jb((jm_getKeywords_0(BasicItemValidation__uget_itemInterface(this)) == 0))) || jt(jb((jm_length_0(jm_getKeywords_0(BasicItemValidation__uget_itemInterface(this))) < 1)))))) || jt(jb((jm_length_0(jm_getKeywords_0(BasicItemValidation__uget_itemInterface(this))) > AbSqlData__sget_MAXSTRING())))))) {
			jm_append_1__hS(l_stringBuffer, jr_concat(jr_concat(jr_literal(&jls_47424a23d2d6, "Keywords value is invalid. Must be < "), jr_strOfLong(AbSqlData__sget_MAXSTRING())), jr_literal(&jls_4e4fd38955c2, " and > 0 characters long.<br />")))
			if (jexc != 0) {
				break
			}
		}
		if jt(jb((jt(jb((jt(jb((jm_getCategory_0(BasicItemValidation__uget_itemInterface(this)) == 0))) || jt(jb((jm_length_0(jm_getCategory_0(BasicItemValidation__uget_itemInterface(this))) < 1)))))) || jt(jb((jm_length_0(jm_getCategory_0(BasicItemValidation__uget_itemInterface(this))) > AbSqlData__sget_MAXSTRING())))))) {
			jm_append_1__hS(l_stringBuffer, jr_concat(jr_concat(jr_literal(&jls_8ea1ad0a21b9, "Category value is invalid. Must be < "), jr_strOfLong(AbSqlData__sget_MAXSTRING())), jr_literal(&jls_4e4fd38955c2, " and > 0 characters long.<br />")))
			if (jexc != 0) {
				break
			}
		}
		if jt(jb((jt(jb((jt(jb((jm_getType_0(BasicItemValidation__uget_itemInterface(this)) == 0))) || jt(jb((jm_length_0(jm_getType_0(BasicItemValidation__uget_itemInterface(this))) < 1)))))) || jt(jb((jm_length_0(jm_getType_0(BasicItemValidation__uget_itemInterface(this))) > AbSqlData__sget_MAXSTRING())))))) {
			jm_append_1__hS(l_stringBuffer, jr_concat(jr_concat(jr_literal(&jls_7829503cb538, "Type value is invalid. Must be < "), jr_strOfLong(AbSqlData__sget_MAXSTRING())), jr_literal(&jls_4e4fd38955c2, " and > 0 characters long.<br />")))
			if (jexc != 0) {
				break
			}
		}
		if jt(jb((jt(jb((jm_getPrice_0(BasicItemValidation__uget_itemInterface(this)) == 0))) || jt(jnot(jm_isValid_0(jm_getPrice_0(BasicItemValidation__uget_itemInterface(this)))))))) {
			jm_append_1__hS(l_stringBuffer, jr_concat(jr_concat(jr_literal(&jls_69f979dfe235, "Price value is invalid. Must be < "), jr_strOfLong(BasicItemValidation__uget_MAXPRICE(this))), jr_literal(&jls_14b9c2f0bcc6, " and > 0 in length.<br />")))
			if (jexc != 0) {
				break
			}
		}
		if jt(jb((jt(jb((jt(jb((jm_getCustoms_0(BasicItemValidation__uget_itemInterface(this)) == 0))) || jt(jb((jm_length_0(jm_getCustoms_0(BasicItemValidation__uget_itemInterface(this))) < 1)))))) || jt(jb((jm_length_0(jm_getCustoms_0(BasicItemValidation__uget_itemInterface(this))) > AbSqlData__sget_MAXNUM())))))) {
			jm_append_1__hS(l_stringBuffer, jr_concat(jr_concat(jr_literal(&jls_82b50e7536d2, "Custom items value is invalid. Must be number < "), jr_strOfLong(AbSqlData__sget_MAXNUM())), jr_literal(&jls_c2ded7c72896, " and > 0 digits.<br />")))
			if (jexc != 0) {
				break
			}
		}
		if jt(jb((jt(jb((jt(jb((jm_getDownloads_0(BasicItemValidation__uget_itemInterface(this)) == 0))) || jt(jb((jm_length_0(jm_getDownloads_0(BasicItemValidation__uget_itemInterface(this))) < 1)))))) || jt(jb((jm_length_0(jm_getDownloads_0(BasicItemValidation__uget_itemInterface(this))) > AbSqlData__sget_MAXNUM())))))) {
			jm_append_1__hS(l_stringBuffer, jr_concat(jr_concat(jr_literal(&jls_70ad9b0cb7e4, "Downloadable item value is invalid. Must be number < "), jr_strOfLong(AbSqlData__sget_MAXNUM())), jr_literal(&jls_c2ded7c72896, " and > 0 digits.<br />")))
			if (jexc != 0) {
				break
			}
		}
		if jt(jb((jt(jb((jt(jb((jm_getGroups_0(BasicItemValidation__uget_itemInterface(this)) == 0))) || jt(jb((jm_length_0(jm_getGroups_0(BasicItemValidation__uget_itemInterface(this))) < 1)))))) || jt(jb((jm_length_0(jm_getGroups_0(BasicItemValidation__uget_itemInterface(this))) > AbSqlData__sget_MAXNUM())))))) {
			jm_append_1__hS(l_stringBuffer, jr_concat(jr_concat(jr_literal(&jls_64faacbc3582, "Group item value is invalid. Must be number < "), jr_strOfLong(AbSqlData__sget_MAXNUM())), jr_literal(&jls_c2ded7c72896, " and > 0 digits.<br />")))
			if (jexc != 0) {
				break
			}
		}
		if jt(jb((jt(jb((jt(jb((jm_getOptions_0(BasicItemValidation__uget_itemInterface(this)) == 0))) || jt(jb((jm_length_0(jm_getOptions_0(BasicItemValidation__uget_itemInterface(this))) < 1)))))) || jt(jb((jm_length_0(jm_getOptions_0(BasicItemValidation__uget_itemInterface(this))) > AbSqlData__sget_MAXNUM())))))) {
			jm_append_1__hS(l_stringBuffer, jr_concat(jr_concat(jr_literal(&jls_95c1fa77fc3d, "Option item value is invalid. Must be number < "), jr_strOfLong(AbSqlData__sget_MAXNUM())), jr_literal(&jls_c2ded7c72896, " and > 0 digits.<br />")))
			if (jexc != 0) {
				break
			}
		}
		if jt(jb((jt(jb((jt(jb((jm_getPermissions_0(BasicItemValidation__uget_itemInterface(this)) == 0))) || jt(jb((jm_length_0(jm_getPermissions_0(BasicItemValidation__uget_itemInterface(this))) < 1)))))) || jt(jb((jm_length_0(jm_getPermissions_0(BasicItemValidation__uget_itemInterface(this))) > AbSqlData__sget_MAXNUM())))))) {
			jm_append_1__hS(l_stringBuffer, jr_concat(jr_concat(jr_literal(&jls_ab1c5c76f4e1, "Permission item value is invalid. Must be number < "), jr_strOfLong(AbSqlData__sget_MAXNUM())), jr_literal(&jls_c2ded7c72896, " and > 0 digits.<br />")))
			if (jexc != 0) {
				break
			}
		}
		if jt(jb((jt(jb((jt(jb((jm_getSpecials_0(BasicItemValidation__uget_itemInterface(this)) == 0))) || jt(jb((jm_length_0(jm_getSpecials_0(BasicItemValidation__uget_itemInterface(this))) < 1)))))) || jt(jb((jm_length_0(jm_getSpecials_0(BasicItemValidation__uget_itemInterface(this))) > AbSqlData__sget_MAXNUM())))))) {
			jm_append_1__hS(l_stringBuffer, jr_concat(jr_concat(jr_literal(&jls_934af960d96b, "Special item value is invalid. Must be number < "), jr_strOfLong(AbSqlData__sget_MAXNUM())), jr_literal(&jls_c2ded7c72896, " and > 0 digits.<br />")))
			if (jexc != 0) {
				break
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
			jm_put_4__hSOSU(BasicItemValidation__uget_logUtil(this), jr_literal(&jls_326bcf2ce63a, "Failed to generate validation error info"), this, jr_literal(&jls_e90de8618f5a, "validationInfo()"), l_e)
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
func BasicItemValidation__m_toValidationInfoDoc_0(this int64) int64 {
	return 0
	return 0
	return 0
}
func BasicItemValidation__m_toValidationInfoNode_1__pO(this int64, p_document int64) int64 {
	var l_document int64 = p_document
	_ = l_document
	return 0
	return 0
	return 0
}
var jls_802081ef9e75 int64 = 0
var jls_ab68ba5fa405 int64 = 0
var jls_c2ded7c72896 int64 = 0
var jls_3464f232c680 int64 = 0
var jls_254ecf30fd8e int64 = 0
var jls_c08350f2b579 int64 = 0
var jls_a7f155147b6a int64 = 0
var jls_ec8f0fba7951 int64 = 0
var jls_1570490327fd int64 = 0
var jls_636603559eb6 int64 = 0
var jls_b3ba1d302061 int64 = 0
var jls_4e4fd38955c2 int64 = 0
var jls_13db1f658f0c int64 = 0
var jls_6a3b5f4195c6 int64 = 0
var jls_8c3976b06abe int64 = 0
var jls_47424a23d2d6 int64 = 0
var jls_8ea1ad0a21b9 int64 = 0
var jls_7829503cb538 int64 = 0
var jls_69f979dfe235 int64 = 0
var jls_14b9c2f0bcc6 int64 = 0
var jls_82b50e7536d2 int64 = 0
var jls_70ad9b0cb7e4 int64 = 0
var jls_64faacbc3582 int64 = 0
var jls_95c1fa77fc3d int64 = 0
var jls_ab1c5c76f4e1 int64 = 0
var jls_934af960d96b int64 = 0
var jls_326bcf2ce63a int64 = 0
var jls_e90de8618f5a int64 = 0
var jls_fe2bbede6208 int64 = 0

