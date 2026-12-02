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
// jpackage org.allbinary.media.image
// jclass AndroidImageUtil extends Object
var AndroidImageUtil__sinit int64 = 0
var AndroidImageUtil__sv_instance int64 = 0
func AndroidImageUtil__sget_instance() int64 {
	AndroidImageUtil__clinit()
	return AndroidImageUtil__sv_instance
	return 0
}
func AndroidImageUtil__sset_instance(v int64) int64 {
	AndroidImageUtil__clinit()
	AndroidImageUtil__sv_instance = v
	return v
	return 0
}
func AndroidImageUtil__clinit() int64 {
	if (AndroidImageUtil__sinit != 0) {
		return 0
	}
	AndroidImageUtil__sinit = 1
	Object__clinit()
	AndroidImageUtil__sv_instance = AndroidImageUtil__new_0()
	return 0
	return 0
}
func AndroidImageUtil__initFields(this int64) int64 {
	return 0
	return 0
}
func AndroidImageUtil__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return AndroidImageUtil__initFields(this)
	return 0
}
func AndroidImageUtil__new_0() int64 {
	AndroidImageUtil__clinit()
	var this int64 = jnew(jcid_AndroidImageUtil, jsize_AndroidImageUtil)
	_ = this
	AndroidImageUtil__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func AndroidImageUtil__s_getInstance_0() int64 {
	AndroidImageUtil__clinit()
	return AndroidImageUtil__sget_instance()
	return 0
	return 0
}
func AndroidImageUtil__m_paintBitmap_3__pOOO(this int64, p_bitmap int64, p_originalBitmap int64, p_paint int64) int64 {
	var l_bitmap int64 = p_bitmap
	_ = l_bitmap
	var l_originalBitmap int64 = p_originalBitmap
	_ = l_originalBitmap
	var l_paint int64 = p_paint
	_ = l_paint
	jm_eraseColor_1__hU(l_bitmap, Color__sget_TRANSPARENT())
	if (jexc != 0) {
		return 0
	}
	var l_canvas int64 = Canvas__new_0()
	_ = l_canvas
	if (jexc != 0) {
		return 0
	}
	jm_setBitmap_1__hO(l_canvas, l_bitmap)
	if (jexc != 0) {
		return 0
	}
	jm_drawBitmap_4__hODDO(l_canvas, l_originalBitmap, jd(0.0), jd(0.0), l_paint)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func AndroidImageUtil__m_paint_3__pOOO(this int64, p_image int64, p_originalImage int64, p_paint int64) int64 {
	var l_image int64 = p_image
	_ = l_image
	var l_originalImage int64 = p_originalImage
	_ = l_originalImage
	var l_paint int64 = p_paint
	_ = l_paint
	var l_androidImage int64 = l_image
	_ = l_androidImage
	jm_eraseColor_1__hU(jm_getBitmap_0(l_androidImage), Color__sget_TRANSPARENT())
	if (jexc != 0) {
		return 0
	}
	var l_canvas int64 = jm_getCanvas_0(l_androidImage)
	_ = l_canvas
	if (jexc != 0) {
		return 0
	}
	var l_originalAndroidImage int64 = l_originalImage
	_ = l_originalAndroidImage
	jm_drawBitmap_4__hUDDO(l_canvas, jm_getBitmap_0(l_originalAndroidImage), jd(0.0), jd(0.0), l_paint)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func AndroidImageUtil__m_rotate_4__pOOOO(this int64, p_image int64, p_originalImage int64, p_matrix int64, p_paint int64) int64 {
	var l_image int64 = p_image
	_ = l_image
	var l_originalImage int64 = p_originalImage
	_ = l_originalImage
	var l_matrix int64 = p_matrix
	_ = l_matrix
	var l_paint int64 = p_paint
	_ = l_paint
	var l_androidImage int64 = l_image
	_ = l_androidImage
	jm_eraseColor_1__hU(jm_getBitmap_0(l_androidImage), Color__sget_TRANSPARENT())
	if (jexc != 0) {
		return 0
	}
	var l_canvas int64 = jm_getCanvas_0(l_androidImage)
	_ = l_canvas
	if (jexc != 0) {
		return 0
	}
	jm_concat_1__hO(l_canvas, l_matrix)
	if (jexc != 0) {
		return 0
	}
	var l_originalAndroidImage int64 = l_originalImage
	_ = l_originalAndroidImage
	jm_drawBitmap_4__hUDDO(l_canvas, jm_getBitmap_0(l_originalAndroidImage), jd(0.0), jd(0.0), l_paint)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}

