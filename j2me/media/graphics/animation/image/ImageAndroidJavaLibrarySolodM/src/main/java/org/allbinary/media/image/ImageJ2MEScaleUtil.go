//
// *
// * AllBinary Open License Version 1
// * Copyright (c) 2023 AllBinary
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
// jclass ImageJ2MEScaleUtil extends Object
var ImageJ2MEScaleUtil__sinit int64 = 0
var ImageJ2MEScaleUtil__sv_instance int64 = 0
func ImageJ2MEScaleUtil__sget_instance() int64 {
	ImageJ2MEScaleUtil__clinit()
	return ImageJ2MEScaleUtil__sv_instance
	return 0
}
func ImageJ2MEScaleUtil__sset_instance(v int64) int64 {
	ImageJ2MEScaleUtil__clinit()
	ImageJ2MEScaleUtil__sv_instance = v
	return v
	return 0
}
func ImageJ2MEScaleUtil__clinit() int64 {
	if (ImageJ2MEScaleUtil__sinit != 0) {
		return 0
	}
	ImageJ2MEScaleUtil__sinit = 1
	Object__clinit()
	ImageJ2MEScaleUtil__sv_instance = ImageJ2MEScaleUtil__new_0()
	return 0
	return 0
}
func ImageJ2MEScaleUtil__initFields(this int64) int64 {
	return 0
	return 0
}
func ImageJ2MEScaleUtil__s_getInstance_0() int64 {
	ImageJ2MEScaleUtil__clinit()
	return ImageJ2MEScaleUtil__sget_instance()
	return 0
	return 0
}
func ImageJ2MEScaleUtil__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	ImageJ2MEScaleUtil__initFields(this)
	return 0
	return 0
}
func ImageJ2MEScaleUtil__new_0() int64 {
	ImageJ2MEScaleUtil__clinit()
	var this int64 = jnew(jcid_ImageJ2MEScaleUtil, jsize_ImageJ2MEScaleUtil)
	_ = this
	ImageJ2MEScaleUtil__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func ImageJ2MEScaleUtil__m_scaleArray_3__pAII(this int64, p_images int64, p_width int64, p_height int64) int64 {
	var l_images int64 = p_images
	_ = l_images
	var l_width int64 = p_width
	_ = l_width
	var l_height int64 = p_height
	_ = l_height
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N71834 bool = true
		_ = jfirst_N71834
		for {
			if (!jfirst_N71834) {
				l_index = ji((l_index + 1))
			}
			jfirst_N71834 = false
			if (!jt(jb((l_index < jr_alen(l_images))))) {
				break
			}
			var l_image int64 = jr_aget(l_images, l_index)
			_ = l_image
			if (jexc != 0) {
				break
			}
			jr_aset(l_images, l_index, jm_createImage2_7__hUODDDDZ(ImageScaleUtil__s_getInstance_0(), GameFeatureImageCacheFactory__s_getInstance_0(), l_image, jd2f(jd((jf(jd2f(jl2d(l_width))) / jf(jd(2.0))))), jd2f(jl2d(jm_getWidth_0(l_image))), jd2f(jl2d(l_height)), jd2f(jl2d(jm_getHeight_0(l_image))), 0))
			if (jexc != 0) {
				break
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return l_images
	return 0
	return 0
}
func ImageJ2MEScaleUtil__m_scale_3__pOII(this int64, p_image int64, p_width int64, p_height int64) int64 {
	var l_image int64 = p_image
	_ = l_image
	var l_width int64 = p_width
	_ = l_width
	var l_height int64 = p_height
	_ = l_height
	return jm_createImage2_7__hUODDDDZ(ImageScaleUtil__s_getInstance_0(), GameFeatureImageCacheFactory__s_getInstance_0(), l_image, jd2f(jl2d(l_width)), jd2f(jl2d(jm_getWidth_0(l_image))), jd2f(jl2d(l_height)), jd2f(jl2d(jm_getHeight_0(l_image))), 0)
	return 0
	return 0
}

