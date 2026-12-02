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
// jpackage org.allbinary.business.context.modules.storefront
// jclass StoreFrontData extends Object
// jfield StoreFrontData CANCEL SELECT INSTALL INSTALL_COMPLETE NAME CURRENTHOSTNAME CURRENTHOSTNAMEPATH CURRENTHOMEHOSTNAME CURRENTHOMEHOSTNAMEPATH HOMEHOSTNAME HOMEHOSTNAMEPATH HOSTNAME HOSTNAMEPATH TESTHOMEHOSTNAME TESTHOMEHOSTNAMEPATH TESTHOSTNAME TESTHOSTNAMEPATH IMAGEPATH STATICPATH CATEGORYPATH INVENTORYCONTROL CONFIGURATION SUBSTORES TAGLOCATION PACKAGELOCATION FTP FTPPATH FTPUSERNAME FTPPASSWORD TESTFTP TESTFTPPATH TESTFTPUSERNAME TESTFTPPASSWORD SELECTSTORENAME
var StoreFrontData__sinit int64 = 0
var StoreFrontData__sv_instance int64 = 0
func StoreFrontData__sget_instance() int64 {
	StoreFrontData__clinit()
	return StoreFrontData__sv_instance
	return 0
}
func StoreFrontData__sset_instance(v int64) int64 {
	StoreFrontData__clinit()
	StoreFrontData__sv_instance = v
	return v
	return 0
}
func StoreFrontData__clinit() int64 {
	if (StoreFrontData__sinit != 0) {
		return 0
	}
	StoreFrontData__sinit = 1
	Object__clinit()
	StoreFrontData__sv_instance = StoreFrontData__new_0()
	return 0
	return 0
}
func StoreFrontData__initFields(this int64) int64 {
	StoreFrontData__uset_CANCEL(this, jr_literal(&jls_8130be44dc6b, "Cancel Store Front"))
	if (jexc != 0) {
		return 0
	}
	StoreFrontData__uset_SELECT(this, jr_literal(&jls_0e82fda46176, "Select Store Front"))
	if (jexc != 0) {
		return 0
	}
	StoreFrontData__uset_INSTALL(this, jr_literal(&jls_a02f66b21975, "Install Store Front"))
	if (jexc != 0) {
		return 0
	}
	StoreFrontData__uset_INSTALL_COMPLETE(this, jr_literal(&jls_14c03a38b850, "Install Store Front Complete"))
	if (jexc != 0) {
		return 0
	}
	StoreFrontData__uset_NAME(this, jr_literal(&jls_8942e0339aed, "STOREFRONT_NAME"))
	if (jexc != 0) {
		return 0
	}
	StoreFrontData__uset_CURRENTHOSTNAME(this, jr_literal(&jls_76d677ad057e, "STOREFRONT_CURRENTHOSTNAME"))
	if (jexc != 0) {
		return 0
	}
	StoreFrontData__uset_CURRENTHOSTNAMEPATH(this, jr_literal(&jls_0db2a00948a0, "STOREFRONT_CURRENTHOSTNAMEPATH"))
	if (jexc != 0) {
		return 0
	}
	StoreFrontData__uset_CURRENTHOMEHOSTNAME(this, jr_literal(&jls_276228004e55, "STOREFRONT_CURRENTHOMEHOSTNAME"))
	if (jexc != 0) {
		return 0
	}
	StoreFrontData__uset_CURRENTHOMEHOSTNAMEPATH(this, jr_literal(&jls_6d4d93eebaf5, "STOREFRONT_CURRENTHOMEHOSTNAMEPATH"))
	if (jexc != 0) {
		return 0
	}
	StoreFrontData__uset_HOMEHOSTNAME(this, jr_literal(&jls_aa06257906cf, "STOREFRONT_HOMEHOSTNAME"))
	if (jexc != 0) {
		return 0
	}
	StoreFrontData__uset_HOMEHOSTNAMEPATH(this, jr_literal(&jls_3082dca2aa0a, "STOREFRONT_HOMEHOSTNAMEPATH"))
	if (jexc != 0) {
		return 0
	}
	StoreFrontData__uset_HOSTNAME(this, jr_literal(&jls_513430c52a63, "STOREFRONT_HOSTNAME"))
	if (jexc != 0) {
		return 0
	}
	StoreFrontData__uset_HOSTNAMEPATH(this, jr_literal(&jls_7e358eb18fd1, "STOREFRONT_HOSTNAMEPATH"))
	if (jexc != 0) {
		return 0
	}
	StoreFrontData__uset_TESTHOMEHOSTNAME(this, jr_literal(&jls_4b40c0916a6c, "STOREFRONT_TESTHOMEHOSTNAME"))
	if (jexc != 0) {
		return 0
	}
	StoreFrontData__uset_TESTHOMEHOSTNAMEPATH(this, jr_literal(&jls_511abdde8195, "STOREFRONT_TESTHOMEHOSTNAMEPATH"))
	if (jexc != 0) {
		return 0
	}
	StoreFrontData__uset_TESTHOSTNAME(this, jr_literal(&jls_b585f0c9ef73, "STOREFRONT_TESTHOSTNAME"))
	if (jexc != 0) {
		return 0
	}
	StoreFrontData__uset_TESTHOSTNAMEPATH(this, jr_literal(&jls_1cc6742746b3, "STOREFRONT_TESTHOSTNAMEPATH"))
	if (jexc != 0) {
		return 0
	}
	StoreFrontData__uset_IMAGEPATH(this, jr_literal(&jls_4d1ea37e3f1e, "STOREFRONT_IMAGEPATH"))
	if (jexc != 0) {
		return 0
	}
	StoreFrontData__uset_STATICPATH(this, jr_literal(&jls_7cbe72b4cf53, "STOREFRONT_STATICPATH"))
	if (jexc != 0) {
		return 0
	}
	StoreFrontData__uset_CATEGORYPATH(this, jr_literal(&jls_9c792e5f8df4, "STOREFRONT_CATEGORYPATH"))
	if (jexc != 0) {
		return 0
	}
	StoreFrontData__uset_INVENTORYCONTROL(this, jr_literal(&jls_e09f992a2b4b, "STOREFRONT_INVENTORYCONTROL"))
	if (jexc != 0) {
		return 0
	}
	StoreFrontData__uset_CONFIGURATION(this, jr_literal(&jls_45c44fa68d49, "STOREFRONT_CONFIGURATION"))
	if (jexc != 0) {
		return 0
	}
	StoreFrontData__uset_SUBSTORES(this, jr_literal(&jls_814e8d54fa8e, "STOREFRONT_SUBSTORES"))
	if (jexc != 0) {
		return 0
	}
	StoreFrontData__uset_TAGLOCATION(this, jr_literal(&jls_8343f8fd8d23, "STOREFRONT_TAGLOCATION"))
	if (jexc != 0) {
		return 0
	}
	StoreFrontData__uset_PACKAGELOCATION(this, jr_literal(&jls_621cb96a6353, "STOREFRONT_PACKAGELOCATION"))
	if (jexc != 0) {
		return 0
	}
	StoreFrontData__uset_FTP(this, jr_literal(&jls_facec20216ca, "STOREFRONT_FTP"))
	if (jexc != 0) {
		return 0
	}
	StoreFrontData__uset_FTPPATH(this, jr_literal(&jls_168e4519db12, "STOREFRONT_FTPPATH"))
	if (jexc != 0) {
		return 0
	}
	StoreFrontData__uset_FTPUSERNAME(this, jr_literal(&jls_15decbb9dca1, "STOREFRONT_FTPUSERNAME"))
	if (jexc != 0) {
		return 0
	}
	StoreFrontData__uset_FTPPASSWORD(this, jr_literal(&jls_2b46d02882dc, "STOREFRONT_FTPPASSWORD"))
	if (jexc != 0) {
		return 0
	}
	StoreFrontData__uset_TESTFTP(this, jr_literal(&jls_f2c927b56490, "STOREFRONT_TESTFTP"))
	if (jexc != 0) {
		return 0
	}
	StoreFrontData__uset_TESTFTPPATH(this, jr_literal(&jls_cff0bb3c8023, "STOREFRONT_TESTFTPPATH"))
	if (jexc != 0) {
		return 0
	}
	StoreFrontData__uset_TESTFTPUSERNAME(this, jr_literal(&jls_3d41901a38de, "STOREFRONT_TESTFTPUSERNAME"))
	if (jexc != 0) {
		return 0
	}
	StoreFrontData__uset_TESTFTPPASSWORD(this, jr_literal(&jls_69fca18cf14e, "STOREFRONT_TESTFTPPASSWORD"))
	if (jexc != 0) {
		return 0
	}
	StoreFrontData__uset_SELECTSTORENAME(this, jr_literal(&jls_549c59e7a334, "STOREFRONT_SELECTSTORENAME"))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func StoreFrontData__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return StoreFrontData__initFields(this)
	return 0
}
func StoreFrontData__new_0() int64 {
	StoreFrontData__clinit()
	var this int64 = jnew(jcid_StoreFrontData, jsize_StoreFrontData)
	_ = this
	StoreFrontData__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func StoreFrontData__s_getInstance_0() int64 {
	StoreFrontData__clinit()
	return StoreFrontData__sget_instance()
	return 0
	return 0
}
var jls_8130be44dc6b int64 = 0
var jls_0e82fda46176 int64 = 0
var jls_a02f66b21975 int64 = 0
var jls_14c03a38b850 int64 = 0
var jls_8942e0339aed int64 = 0
var jls_76d677ad057e int64 = 0
var jls_0db2a00948a0 int64 = 0
var jls_276228004e55 int64 = 0
var jls_6d4d93eebaf5 int64 = 0
var jls_aa06257906cf int64 = 0
var jls_3082dca2aa0a int64 = 0
var jls_513430c52a63 int64 = 0
var jls_7e358eb18fd1 int64 = 0
var jls_4b40c0916a6c int64 = 0
var jls_511abdde8195 int64 = 0
var jls_b585f0c9ef73 int64 = 0
var jls_1cc6742746b3 int64 = 0
var jls_4d1ea37e3f1e int64 = 0
var jls_7cbe72b4cf53 int64 = 0
var jls_9c792e5f8df4 int64 = 0
var jls_e09f992a2b4b int64 = 0
var jls_45c44fa68d49 int64 = 0
var jls_814e8d54fa8e int64 = 0
var jls_8343f8fd8d23 int64 = 0
var jls_621cb96a6353 int64 = 0
var jls_facec20216ca int64 = 0
var jls_168e4519db12 int64 = 0
var jls_15decbb9dca1 int64 = 0
var jls_2b46d02882dc int64 = 0
var jls_f2c927b56490 int64 = 0
var jls_cff0bb3c8023 int64 = 0
var jls_3d41901a38de int64 = 0
var jls_69fca18cf14e int64 = 0
var jls_549c59e7a334 int64 = 0

