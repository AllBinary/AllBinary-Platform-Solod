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
// jpackage org.allbinary.logic.visual.media
// jclass MediaDataFactory extends Object
// jfield MediaDataFactory AVI BMP CEL FITS FLI GBR GIF GIH JPG PIX PNG PNM PSD PSP PS SGI SWF TGA TIFF WMF
var MediaDataFactory__sinit int64 = 0
var MediaDataFactory__sv_instance int64 = 0
func MediaDataFactory__sget_instance() int64 {
	MediaDataFactory__clinit()
	return MediaDataFactory__sv_instance
	return 0
}
func MediaDataFactory__sset_instance(v int64) int64 {
	MediaDataFactory__clinit()
	MediaDataFactory__sv_instance = v
	return v
	return 0
}
func MediaDataFactory__clinit() int64 {
	if (MediaDataFactory__sinit != 0) {
		return 0
	}
	MediaDataFactory__sinit = 1
	Object__clinit()
	MediaDataFactory__sv_instance = MediaDataFactory__new_0()
	return 0
	return 0
}
func MediaDataFactory__initFields(this int64) int64 {
	MediaDataFactory__uset_AVI(this, MediaData__new_1(jr_literal(&jls_3c554cbf991a, "avi")))
	if (jexc != 0) {
		return 0
	}
	MediaDataFactory__uset_BMP(this, MediaData__new_1(jr_literal(&jls_af015e8fde3c, "bmp")))
	if (jexc != 0) {
		return 0
	}
	MediaDataFactory__uset_CEL(this, MediaData__new_1(jr_literal(&jls_2564deded324, "cel")))
	if (jexc != 0) {
		return 0
	}
	MediaDataFactory__uset_FITS(this, MediaData__new_1(jr_literal(&jls_7ef4a0d5e9af, "fits")))
	if (jexc != 0) {
		return 0
	}
	MediaDataFactory__uset_FLI(this, MediaData__new_1(jr_literal(&jls_455d64592721, "fli")))
	if (jexc != 0) {
		return 0
	}
	MediaDataFactory__uset_GBR(this, MediaData__new_1(jr_literal(&jls_70d3cd1eb7b1, "gbr")))
	if (jexc != 0) {
		return 0
	}
	MediaDataFactory__uset_GIF(this, MediaData__new_1(jr_literal(&jls_8678f3b06e30, "gif")))
	if (jexc != 0) {
		return 0
	}
	MediaDataFactory__uset_GIH(this, MediaData__new_1(jr_literal(&jls_6d8ca046b65f, "gih")))
	if (jexc != 0) {
		return 0
	}
	MediaDataFactory__uset_JPG(this, MediaData__new_1(jr_literal(&jls_c0e7d3d3780b, "jpg")))
	if (jexc != 0) {
		return 0
	}
	MediaDataFactory__uset_PIX(this, MediaData__new_1(jr_literal(&jls_2cc6489491da, "pix")))
	if (jexc != 0) {
		return 0
	}
	MediaDataFactory__uset_PNG(this, MediaData__new_1(jr_literal(&jls_db88924569b9, "png")))
	if (jexc != 0) {
		return 0
	}
	MediaDataFactory__uset_PNM(this, MediaData__new_1(jr_literal(&jls_38cba4597d84, "pnm")))
	if (jexc != 0) {
		return 0
	}
	MediaDataFactory__uset_PSD(this, MediaData__new_1(jr_literal(&jls_73d7adab1d05, "psd")))
	if (jexc != 0) {
		return 0
	}
	MediaDataFactory__uset_PSP(this, MediaData__new_1(jr_literal(&jls_d3fb5ad20464, "psp")))
	if (jexc != 0) {
		return 0
	}
	MediaDataFactory__uset_PS(this, MediaData__new_1(jr_literal(&jls_13434d14a7cd, "ps")))
	if (jexc != 0) {
		return 0
	}
	MediaDataFactory__uset_SGI(this, MediaData__new_1(jr_literal(&jls_a8be652db674, "SGI")))
	if (jexc != 0) {
		return 0
	}
	MediaDataFactory__uset_SWF(this, MediaData__new_1(jr_literal(&jls_1abe581bba86, "swf")))
	if (jexc != 0) {
		return 0
	}
	MediaDataFactory__uset_TGA(this, MediaData__new_1(jr_literal(&jls_1c56bf8af29d, "tga")))
	if (jexc != 0) {
		return 0
	}
	MediaDataFactory__uset_TIFF(this, MediaData__new_1(jr_literal(&jls_5451c8be2e92, "tiff")))
	if (jexc != 0) {
		return 0
	}
	MediaDataFactory__uset_WMF(this, MediaData__new_1(jr_literal(&jls_98782acb937e, "wmf")))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func MediaDataFactory__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return MediaDataFactory__initFields(this)
	return 0
}
func MediaDataFactory__new_0() int64 {
	MediaDataFactory__clinit()
	var this int64 = jnew(jcid_MediaDataFactory, jsize_MediaDataFactory)
	_ = this
	MediaDataFactory__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func MediaDataFactory__s_getInstance_0() int64 {
	MediaDataFactory__clinit()
	return MediaDataFactory__sget_instance()
	return 0
	return 0
}
var jls_3c554cbf991a int64 = 0
var jls_af015e8fde3c int64 = 0
var jls_2564deded324 int64 = 0
var jls_7ef4a0d5e9af int64 = 0
var jls_455d64592721 int64 = 0
var jls_70d3cd1eb7b1 int64 = 0
var jls_8678f3b06e30 int64 = 0
var jls_6d8ca046b65f int64 = 0
var jls_c0e7d3d3780b int64 = 0
var jls_2cc6489491da int64 = 0
var jls_db88924569b9 int64 = 0
var jls_38cba4597d84 int64 = 0
var jls_73d7adab1d05 int64 = 0
var jls_d3fb5ad20464 int64 = 0
var jls_13434d14a7cd int64 = 0
var jls_a8be652db674 int64 = 0
var jls_1abe581bba86 int64 = 0
var jls_1c56bf8af29d int64 = 0
var jls_5451c8be2e92 int64 = 0
var jls_98782acb937e int64 = 0

