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
// jpackage org.allbinary.business.user.commerce.money.payment.gateway.transaction
// jclass PaymentTransactionKeysFactory extends Object
// jfield PaymentTransactionKeysFactory TRXTYPE TENDER ACCT EXPDATE AMT AUTHCODE MICR CHECKNUM NAME STREET CITY STATE ZIP DL EMAIL COMMENT1 COMMENT2 ORIGID PONUM DESC DESC1TO4 INVNUM SHIPTOZIP SWIPE TAXAMT COMMCARD DUTYAMT FRIEGHTAMT ORDERDATE TAXEXEMPT COUNTRYCODE CUSTCODE CVV2 ABA ACCTTYPE DISCOUNT FIRSTNAME LASTNAME SHIPFROMZIP PRENOTE CHKTYPE DOB PHONENUM SS COMPANYNAME COUNTRY FREIGHTAMT SHIPTOCITY SHIPTOFIRSTNAME SHIPTOLASTNAME SHIPTOSTATE SHIPTOSTREET SPECIAL1 SPECIAL2 SPECIAL3 PARTNER VENDOR USER PWD CHKNUM AVSADDR AVSZIP PNREF RESPMSG RESULT ORIGRESULT STATUS FRAUDCODE FRAUDMSG ERRCODE SCORE REASON1 REASON2 REASON3 EXCEPTION1 EXCEPTION2 EXCEPTION3 EXCEPTION4 EXCEPTION5 EXCEPTION6 EXCEPTION7
var PaymentTransactionKeysFactory__sinit int64 = 0
var PaymentTransactionKeysFactory__sv_instance int64 = 0
func PaymentTransactionKeysFactory__sget_instance() int64 {
	PaymentTransactionKeysFactory__clinit()
	return PaymentTransactionKeysFactory__sv_instance
	return 0
}
func PaymentTransactionKeysFactory__sset_instance(v int64) int64 {
	PaymentTransactionKeysFactory__clinit()
	PaymentTransactionKeysFactory__sv_instance = v
	return v
	return 0
}
func PaymentTransactionKeysFactory__clinit() int64 {
	if (PaymentTransactionKeysFactory__sinit != 0) {
		return 0
	}
	PaymentTransactionKeysFactory__sinit = 1
	Object__clinit()
	PaymentTransactionKeysFactory__sv_instance = PaymentTransactionKeysFactory__new_0()
	return 0
	return 0
}
func PaymentTransactionKeysFactory__initFields(this int64) int64 {
	PaymentTransactionKeysFactory__uset_TRXTYPE(this, PaymentTransactionKeys__new_1(jr_literal(&jls_0019658722ac, "TRXTYPE")))
	if (jexc != 0) {
		return 0
	}
	PaymentTransactionKeysFactory__uset_TENDER(this, PaymentTransactionKeys__new_1(jr_literal(&jls_1839c4f846b6, "TENDER")))
	if (jexc != 0) {
		return 0
	}
	PaymentTransactionKeysFactory__uset_ACCT(this, PaymentTransactionKeys__new_1(jr_literal(&jls_0517f445219d, "ACCT")))
	if (jexc != 0) {
		return 0
	}
	PaymentTransactionKeysFactory__uset_EXPDATE(this, PaymentTransactionKeys__new_1(jr_literal(&jls_e216e43c40b8, "EXPDATE")))
	if (jexc != 0) {
		return 0
	}
	PaymentTransactionKeysFactory__uset_AMT(this, PaymentTransactionKeys__new_1(jr_literal(&jls_aee67d6941fa, "AMT")))
	if (jexc != 0) {
		return 0
	}
	PaymentTransactionKeysFactory__uset_AUTHCODE(this, PaymentTransactionKeys__new_1(jr_literal(&jls_5681264af93f, "AUTHCODE")))
	if (jexc != 0) {
		return 0
	}
	PaymentTransactionKeysFactory__uset_MICR(this, PaymentTransactionKeys__new_1(jr_literal(&jls_2ee80b09c8a1, "MICR")))
	if (jexc != 0) {
		return 0
	}
	PaymentTransactionKeysFactory__uset_CHECKNUM(this, PaymentTransactionKeys__new_1(jr_literal(&jls_3cd4ee8f032d, "CHECKNUM")))
	if (jexc != 0) {
		return 0
	}
	PaymentTransactionKeysFactory__uset_NAME(this, PaymentTransactionKeys__new_1(jr_literal(&jls_4c16e96bcf92, "NAME")))
	if (jexc != 0) {
		return 0
	}
	PaymentTransactionKeysFactory__uset_STREET(this, PaymentTransactionKeys__new_1(jr_literal(&jls_8daf01a3d834, "STREET")))
	if (jexc != 0) {
		return 0
	}
	PaymentTransactionKeysFactory__uset_CITY(this, PaymentTransactionKeys__new_1(jr_literal(&jls_ff5185ada38d, "CITY")))
	if (jexc != 0) {
		return 0
	}
	PaymentTransactionKeysFactory__uset_STATE(this, PaymentTransactionKeys__new_1(jr_literal(&jls_e803fc526d7a, "STATE")))
	if (jexc != 0) {
		return 0
	}
	PaymentTransactionKeysFactory__uset_ZIP(this, PaymentTransactionKeys__new_1(jr_literal(&jls_d4d16eb6f9a0, "ZIP")))
	if (jexc != 0) {
		return 0
	}
	PaymentTransactionKeysFactory__uset_DL(this, PaymentTransactionKeys__new_1(jr_literal(&jls_78d5ffcf0a0c, "DL")))
	if (jexc != 0) {
		return 0
	}
	PaymentTransactionKeysFactory__uset_EMAIL(this, PaymentTransactionKeys__new_1(jr_literal(&jls_1bfc8a6484e3, "EMAIL")))
	if (jexc != 0) {
		return 0
	}
	PaymentTransactionKeysFactory__uset_COMMENT1(this, PaymentTransactionKeys__new_1(jr_literal(&jls_07b5d91fd1c8, "COMMENT1")))
	if (jexc != 0) {
		return 0
	}
	PaymentTransactionKeysFactory__uset_COMMENT2(this, PaymentTransactionKeys__new_1(jr_literal(&jls_16a895391c00, "COMMENT2")))
	if (jexc != 0) {
		return 0
	}
	PaymentTransactionKeysFactory__uset_ORIGID(this, PaymentTransactionKeys__new_1(jr_literal(&jls_29fd5651f455, "ORIGID")))
	if (jexc != 0) {
		return 0
	}
	PaymentTransactionKeysFactory__uset_PONUM(this, PaymentTransactionKeys__new_1(jr_literal(&jls_43c30d8b5d89, "PONUM")))
	if (jexc != 0) {
		return 0
	}
	PaymentTransactionKeysFactory__uset_DESC(this, PaymentTransactionKeys__new_1(jr_literal(&jls_e41496406070, "PaymentTransactionDESC")))
	if (jexc != 0) {
		return 0
	}
	PaymentTransactionKeysFactory__uset_DESC1TO4(this, PaymentTransactionKeys__new_1(jr_literal(&jls_47a60b9c7cb0, "DESC1TO4")))
	if (jexc != 0) {
		return 0
	}
	PaymentTransactionKeysFactory__uset_INVNUM(this, PaymentTransactionKeys__new_1(jr_literal(&jls_08e35f4c122f, "INVNUM")))
	if (jexc != 0) {
		return 0
	}
	PaymentTransactionKeysFactory__uset_SHIPTOZIP(this, PaymentTransactionKeys__new_1(jr_literal(&jls_749aa2b3ee7e, "SHIPTOZIP")))
	if (jexc != 0) {
		return 0
	}
	PaymentTransactionKeysFactory__uset_SWIPE(this, PaymentTransactionKeys__new_1(jr_literal(&jls_41307533f75a, "SWIPE")))
	if (jexc != 0) {
		return 0
	}
	PaymentTransactionKeysFactory__uset_TAXAMT(this, PaymentTransactionKeys__new_1(jr_literal(&jls_a97db971fbc9, "TAXAMT")))
	if (jexc != 0) {
		return 0
	}
	PaymentTransactionKeysFactory__uset_COMMCARD(this, PaymentTransactionKeys__new_1(jr_literal(&jls_10f93ec9da3d, "COMMCARD")))
	if (jexc != 0) {
		return 0
	}
	PaymentTransactionKeysFactory__uset_DUTYAMT(this, PaymentTransactionKeys__new_1(jr_literal(&jls_e0e8c55b1baa, "DUTYAMT")))
	if (jexc != 0) {
		return 0
	}
	PaymentTransactionKeysFactory__uset_FRIEGHTAMT(this, PaymentTransactionKeys__new_1(jr_literal(&jls_fba40f19e340, "FRIEGHTAMT")))
	if (jexc != 0) {
		return 0
	}
	PaymentTransactionKeysFactory__uset_ORDERDATE(this, PaymentTransactionKeys__new_1(jr_literal(&jls_a5f6838808de, "ORDERDATE")))
	if (jexc != 0) {
		return 0
	}
	PaymentTransactionKeysFactory__uset_TAXEXEMPT(this, PaymentTransactionKeys__new_1(jr_literal(&jls_b8704ab54428, "TAXEXEMPT")))
	if (jexc != 0) {
		return 0
	}
	PaymentTransactionKeysFactory__uset_COUNTRYCODE(this, PaymentTransactionKeys__new_1(jr_literal(&jls_8e806eef0712, "COUNTRYCODE")))
	if (jexc != 0) {
		return 0
	}
	PaymentTransactionKeysFactory__uset_CUSTCODE(this, PaymentTransactionKeys__new_1(jr_literal(&jls_85ada9ba9a3a, "CUSTCODE")))
	if (jexc != 0) {
		return 0
	}
	PaymentTransactionKeysFactory__uset_CVV2(this, PaymentTransactionKeys__new_1(jr_literal(&jls_729ca876d307, "CVV2")))
	if (jexc != 0) {
		return 0
	}
	PaymentTransactionKeysFactory__uset_ABA(this, PaymentTransactionKeys__new_1(jr_literal(&jls_9eba90849e4f, "ABA")))
	if (jexc != 0) {
		return 0
	}
	PaymentTransactionKeysFactory__uset_ACCTTYPE(this, PaymentTransactionKeys__new_1(jr_literal(&jls_00a10b874fb8, "ACCTTYPE")))
	if (jexc != 0) {
		return 0
	}
	PaymentTransactionKeysFactory__uset_DISCOUNT(this, PaymentTransactionKeys__new_1(jr_literal(&jls_1908528858bd, "DISCOUNT")))
	if (jexc != 0) {
		return 0
	}
	PaymentTransactionKeysFactory__uset_FIRSTNAME(this, PaymentTransactionKeys__new_1(jr_literal(&jls_9a740fb4e2f6, "FIRSTNAME")))
	if (jexc != 0) {
		return 0
	}
	PaymentTransactionKeysFactory__uset_LASTNAME(this, PaymentTransactionKeys__new_1(jr_literal(&jls_f5845a334e1e, "LASNAME")))
	if (jexc != 0) {
		return 0
	}
	PaymentTransactionKeysFactory__uset_SHIPFROMZIP(this, PaymentTransactionKeys__new_1(jr_literal(&jls_e5ab4663ec93, "SHIPFROMZIP")))
	if (jexc != 0) {
		return 0
	}
	PaymentTransactionKeysFactory__uset_PRENOTE(this, PaymentTransactionKeys__new_1(jr_literal(&jls_3023c799204c, "PRENOTE")))
	if (jexc != 0) {
		return 0
	}
	PaymentTransactionKeysFactory__uset_CHKTYPE(this, PaymentTransactionKeys__new_1(jr_literal(&jls_ca5f8c97abff, "CHKTYPE")))
	if (jexc != 0) {
		return 0
	}
	PaymentTransactionKeysFactory__uset_DOB(this, PaymentTransactionKeys__new_1(jr_literal(&jls_cfd7e20aff67, "DOB")))
	if (jexc != 0) {
		return 0
	}
	PaymentTransactionKeysFactory__uset_PHONENUM(this, PaymentTransactionKeys__new_1(jr_literal(&jls_43ffcbccc3e9, "PHONENUM")))
	if (jexc != 0) {
		return 0
	}
	PaymentTransactionKeysFactory__uset_SS(this, PaymentTransactionKeys__new_1(jr_literal(&jls_869a27132cec, "SS")))
	if (jexc != 0) {
		return 0
	}
	PaymentTransactionKeysFactory__uset_COMPANYNAME(this, PaymentTransactionKeys__new_1(jr_literal(&jls_be88f8645327, "COMPANYNAME")))
	if (jexc != 0) {
		return 0
	}
	PaymentTransactionKeysFactory__uset_COUNTRY(this, PaymentTransactionKeys__new_1(jr_literal(&jls_595a1ecb9bb2, "COUNTRY")))
	if (jexc != 0) {
		return 0
	}
	PaymentTransactionKeysFactory__uset_FREIGHTAMT(this, PaymentTransactionKeys__new_1(jr_literal(&jls_cdfa40add5df, "FREIGHTAMT")))
	if (jexc != 0) {
		return 0
	}
	PaymentTransactionKeysFactory__uset_SHIPTOCITY(this, PaymentTransactionKeys__new_1(jr_literal(&jls_565ef90ff58b, "SHIPTOCITY")))
	if (jexc != 0) {
		return 0
	}
	PaymentTransactionKeysFactory__uset_SHIPTOFIRSTNAME(this, PaymentTransactionKeys__new_1(jr_literal(&jls_1b9c2b852a9c, "SHIPTOFIRSTNAME")))
	if (jexc != 0) {
		return 0
	}
	PaymentTransactionKeysFactory__uset_SHIPTOLASTNAME(this, PaymentTransactionKeys__new_1(jr_literal(&jls_22f935dde1ea, "SHIPTOLASTNAME")))
	if (jexc != 0) {
		return 0
	}
	PaymentTransactionKeysFactory__uset_SHIPTOSTATE(this, PaymentTransactionKeys__new_1(jr_literal(&jls_836ac0a88ed6, "SHIPTOSTATE")))
	if (jexc != 0) {
		return 0
	}
	PaymentTransactionKeysFactory__uset_SHIPTOSTREET(this, PaymentTransactionKeys__new_1(jr_literal(&jls_a5999692ebaa, "SHIPTOSTREET")))
	if (jexc != 0) {
		return 0
	}
	PaymentTransactionKeysFactory__uset_SPECIAL1(this, PaymentTransactionKeys__new_1(jr_literal(&jls_7ffc71dacfd1, "SPECIAL1")))
	if (jexc != 0) {
		return 0
	}
	PaymentTransactionKeysFactory__uset_SPECIAL2(this, PaymentTransactionKeys__new_1(jr_literal(&jls_8d8ee27d83c0, "SPECIAL2")))
	if (jexc != 0) {
		return 0
	}
	PaymentTransactionKeysFactory__uset_SPECIAL3(this, PaymentTransactionKeys__new_1(jr_literal(&jls_48e982429e27, "SPECIAL3")))
	if (jexc != 0) {
		return 0
	}
	PaymentTransactionKeysFactory__uset_PARTNER(this, PaymentTransactionKeys__new_1(jr_literal(&jls_fedd7c94b253, "PARTNER")))
	if (jexc != 0) {
		return 0
	}
	PaymentTransactionKeysFactory__uset_VENDOR(this, PaymentTransactionKeys__new_1(jr_literal(&jls_60fa6fe3f966, "VENDOR")))
	if (jexc != 0) {
		return 0
	}
	PaymentTransactionKeysFactory__uset_USER(this, PaymentTransactionKeys__new_1(jr_literal(&jls_9bf5eba08082, "USER")))
	if (jexc != 0) {
		return 0
	}
	PaymentTransactionKeysFactory__uset_PWD(this, PaymentTransactionKeys__new_1(jr_literal(&jls_4ff9d9c505a7, "PWD")))
	if (jexc != 0) {
		return 0
	}
	PaymentTransactionKeysFactory__uset_CHKNUM(this, PaymentTransactionKeys__new_1(jr_literal(&jls_0345d2c13ea0, "CHKNUM")))
	if (jexc != 0) {
		return 0
	}
	PaymentTransactionKeysFactory__uset_AVSADDR(this, PaymentTransactionKeys__new_1(jr_literal(&jls_80f7058a2f5d, "AVSADDR")))
	if (jexc != 0) {
		return 0
	}
	PaymentTransactionKeysFactory__uset_AVSZIP(this, PaymentTransactionKeys__new_1(jr_literal(&jls_715a51595f7d, "AVSZIP")))
	if (jexc != 0) {
		return 0
	}
	PaymentTransactionKeysFactory__uset_PNREF(this, PaymentTransactionKeys__new_1(jr_literal(&jls_253a4dd1f8ea, "PNREF")))
	if (jexc != 0) {
		return 0
	}
	PaymentTransactionKeysFactory__uset_RESPMSG(this, PaymentTransactionKeys__new_1(jr_literal(&jls_0effc0007f8b, "RESPMSG")))
	if (jexc != 0) {
		return 0
	}
	PaymentTransactionKeysFactory__uset_RESULT(this, PaymentTransactionKeys__new_1(jr_literal(&jls_dd4bc3ca2efb, "RESULT")))
	if (jexc != 0) {
		return 0
	}
	PaymentTransactionKeysFactory__uset_ORIGRESULT(this, PaymentTransactionKeys__new_1(jr_literal(&jls_ef4d2d531457, "ORIGRESULT")))
	if (jexc != 0) {
		return 0
	}
	PaymentTransactionKeysFactory__uset_STATUS(this, PaymentTransactionKeys__new_1(jr_literal(&jls_a5f1a898de62, "STATUS")))
	if (jexc != 0) {
		return 0
	}
	PaymentTransactionKeysFactory__uset_FRAUDCODE(this, PaymentTransactionKeys__new_1(jr_literal(&jls_f04da4313813, "FRAUDCODE")))
	if (jexc != 0) {
		return 0
	}
	PaymentTransactionKeysFactory__uset_FRAUDMSG(this, PaymentTransactionKeys__new_1(jr_literal(&jls_9aa6a97df23f, "FRAUDMSG")))
	if (jexc != 0) {
		return 0
	}
	PaymentTransactionKeysFactory__uset_ERRCODE(this, PaymentTransactionKeys__new_1(jr_literal(&jls_c33f8567590a, "ERRCODE")))
	if (jexc != 0) {
		return 0
	}
	PaymentTransactionKeysFactory__uset_SCORE(this, PaymentTransactionKeys__new_1(jr_literal(&jls_fd4ce13e6a0a, "SCORE")))
	if (jexc != 0) {
		return 0
	}
	PaymentTransactionKeysFactory__uset_REASON1(this, PaymentTransactionKeys__new_1(jr_literal(&jls_5fc0093b10b9, "REASON1")))
	if (jexc != 0) {
		return 0
	}
	PaymentTransactionKeysFactory__uset_REASON2(this, PaymentTransactionKeys__new_1(jr_literal(&jls_b981e3bd6b4a, "REASON2")))
	if (jexc != 0) {
		return 0
	}
	PaymentTransactionKeysFactory__uset_REASON3(this, PaymentTransactionKeys__new_1(jr_literal(&jls_b3a0f19c24f4, "REASON3")))
	if (jexc != 0) {
		return 0
	}
	PaymentTransactionKeysFactory__uset_EXCEPTION1(this, PaymentTransactionKeys__new_1(jr_literal(&jls_78cb72b65aa4, "EXCEPTION1")))
	if (jexc != 0) {
		return 0
	}
	PaymentTransactionKeysFactory__uset_EXCEPTION2(this, PaymentTransactionKeys__new_1(jr_literal(&jls_0b15a1b2120d, "EXCEPTION2")))
	if (jexc != 0) {
		return 0
	}
	PaymentTransactionKeysFactory__uset_EXCEPTION3(this, PaymentTransactionKeys__new_1(jr_literal(&jls_8f81c675fd57, "EXCEPTION3")))
	if (jexc != 0) {
		return 0
	}
	PaymentTransactionKeysFactory__uset_EXCEPTION4(this, PaymentTransactionKeys__new_1(jr_literal(&jls_3ffbfc51a33c, "EXCEPTION4")))
	if (jexc != 0) {
		return 0
	}
	PaymentTransactionKeysFactory__uset_EXCEPTION5(this, PaymentTransactionKeys__new_1(jr_literal(&jls_be0f13efba87, "EXCEPTION5")))
	if (jexc != 0) {
		return 0
	}
	PaymentTransactionKeysFactory__uset_EXCEPTION6(this, PaymentTransactionKeys__new_1(jr_literal(&jls_4cab4dd9ba74, "EXCEPTION6")))
	if (jexc != 0) {
		return 0
	}
	PaymentTransactionKeysFactory__uset_EXCEPTION7(this, PaymentTransactionKeys__new_1(jr_literal(&jls_3f73a337f701, "EXCEPTION7")))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func PaymentTransactionKeysFactory__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return PaymentTransactionKeysFactory__initFields(this)
	return 0
}
func PaymentTransactionKeysFactory__new_0() int64 {
	PaymentTransactionKeysFactory__clinit()
	var this int64 = jnew(jcid_PaymentTransactionKeysFactory, jsize_PaymentTransactionKeysFactory)
	_ = this
	PaymentTransactionKeysFactory__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func PaymentTransactionKeysFactory__s_getInstance_0() int64 {
	PaymentTransactionKeysFactory__clinit()
	return PaymentTransactionKeysFactory__sget_instance()
	return 0
	return 0
}
var jls_0019658722ac int64 = 0
var jls_1839c4f846b6 int64 = 0
var jls_0517f445219d int64 = 0
var jls_e216e43c40b8 int64 = 0
var jls_aee67d6941fa int64 = 0
var jls_5681264af93f int64 = 0
var jls_2ee80b09c8a1 int64 = 0
var jls_3cd4ee8f032d int64 = 0
var jls_4c16e96bcf92 int64 = 0
var jls_8daf01a3d834 int64 = 0
var jls_ff5185ada38d int64 = 0
var jls_e803fc526d7a int64 = 0
var jls_d4d16eb6f9a0 int64 = 0
var jls_78d5ffcf0a0c int64 = 0
var jls_1bfc8a6484e3 int64 = 0
var jls_07b5d91fd1c8 int64 = 0
var jls_16a895391c00 int64 = 0
var jls_29fd5651f455 int64 = 0
var jls_43c30d8b5d89 int64 = 0
var jls_e41496406070 int64 = 0
var jls_47a60b9c7cb0 int64 = 0
var jls_08e35f4c122f int64 = 0
var jls_749aa2b3ee7e int64 = 0
var jls_41307533f75a int64 = 0
var jls_a97db971fbc9 int64 = 0
var jls_10f93ec9da3d int64 = 0
var jls_e0e8c55b1baa int64 = 0
var jls_fba40f19e340 int64 = 0
var jls_a5f6838808de int64 = 0
var jls_b8704ab54428 int64 = 0
var jls_8e806eef0712 int64 = 0
var jls_85ada9ba9a3a int64 = 0
var jls_729ca876d307 int64 = 0
var jls_9eba90849e4f int64 = 0
var jls_00a10b874fb8 int64 = 0
var jls_1908528858bd int64 = 0
var jls_9a740fb4e2f6 int64 = 0
var jls_f5845a334e1e int64 = 0
var jls_e5ab4663ec93 int64 = 0
var jls_3023c799204c int64 = 0
var jls_ca5f8c97abff int64 = 0
var jls_cfd7e20aff67 int64 = 0
var jls_43ffcbccc3e9 int64 = 0
var jls_869a27132cec int64 = 0
var jls_be88f8645327 int64 = 0
var jls_595a1ecb9bb2 int64 = 0
var jls_cdfa40add5df int64 = 0
var jls_565ef90ff58b int64 = 0
var jls_1b9c2b852a9c int64 = 0
var jls_22f935dde1ea int64 = 0
var jls_836ac0a88ed6 int64 = 0
var jls_a5999692ebaa int64 = 0
var jls_7ffc71dacfd1 int64 = 0
var jls_8d8ee27d83c0 int64 = 0
var jls_48e982429e27 int64 = 0
var jls_fedd7c94b253 int64 = 0
var jls_60fa6fe3f966 int64 = 0
var jls_9bf5eba08082 int64 = 0
var jls_4ff9d9c505a7 int64 = 0
var jls_0345d2c13ea0 int64 = 0
var jls_80f7058a2f5d int64 = 0
var jls_715a51595f7d int64 = 0
var jls_253a4dd1f8ea int64 = 0
var jls_0effc0007f8b int64 = 0
var jls_dd4bc3ca2efb int64 = 0
var jls_ef4d2d531457 int64 = 0
var jls_a5f1a898de62 int64 = 0
var jls_f04da4313813 int64 = 0
var jls_9aa6a97df23f int64 = 0
var jls_c33f8567590a int64 = 0
var jls_fd4ce13e6a0a int64 = 0
var jls_5fc0093b10b9 int64 = 0
var jls_b981e3bd6b4a int64 = 0
var jls_b3a0f19c24f4 int64 = 0
var jls_78cb72b65aa4 int64 = 0
var jls_0b15a1b2120d int64 = 0
var jls_8f81c675fd57 int64 = 0
var jls_3ffbfc51a33c int64 = 0
var jls_be0f13efba87 int64 = 0
var jls_4cab4dd9ba74 int64 = 0
var jls_3f73a337f701 int64 = 0

