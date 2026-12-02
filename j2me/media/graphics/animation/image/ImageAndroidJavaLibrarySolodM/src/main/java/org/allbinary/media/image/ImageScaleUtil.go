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
// jclass ImageScaleUtil extends Object
// jfield ImageScaleUtil logUtil commonStrings anchor imageBasicArrayList scaledImageBasicArrayList scaleXBasicArrayList scaleYBasicArrayList
var ImageScaleUtil__sinit int64 = 0
var ImageScaleUtil__sv_instance int64 = 0
func ImageScaleUtil__sget_instance() int64 {
	ImageScaleUtil__clinit()
	return ImageScaleUtil__sv_instance
	return 0
}
func ImageScaleUtil__sset_instance(v int64) int64 {
	ImageScaleUtil__clinit()
	ImageScaleUtil__sv_instance = v
	return v
	return 0
}
func ImageScaleUtil__clinit() int64 {
	if (ImageScaleUtil__sinit != 0) {
		return 0
	}
	ImageScaleUtil__sinit = 1
	Object__clinit()
	ImageScaleUtil__sv_instance = ImageScaleUtil__new_0()
	return 0
	return 0
}
func ImageScaleUtil__initFields(this int64) int64 {
	ImageScaleUtil__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	ImageScaleUtil__uset_commonStrings(this, CommonStrings__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	ImageScaleUtil__uset_anchor(this, Anchor__sget_TOP_LEFT())
	if (jexc != 0) {
		return 0
	}
	ImageScaleUtil__uset_imageBasicArrayList(this, BasicArrayListD__new_0())
	if (jexc != 0) {
		return 0
	}
	ImageScaleUtil__uset_scaledImageBasicArrayList(this, BasicArrayListD__new_0())
	if (jexc != 0) {
		return 0
	}
	ImageScaleUtil__uset_scaleXBasicArrayList(this, BasicArrayListD__new_0())
	if (jexc != 0) {
		return 0
	}
	ImageScaleUtil__uset_scaleYBasicArrayList(this, BasicArrayListD__new_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func ImageScaleUtil__s_getInstance_0() int64 {
	ImageScaleUtil__clinit()
	return ImageScaleUtil__sget_instance()
	return 0
	return 0
}
func ImageScaleUtil__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	ImageScaleUtil__initFields(this)
	return 0
	return 0
}
func ImageScaleUtil__new_0() int64 {
	ImageScaleUtil__clinit()
	var this int64 = jnew(jcid_ImageScaleUtil, jsize_ImageScaleUtil)
	_ = this
	ImageScaleUtil__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func ImageScaleUtil__m_createImage2_7__pOODDDDZ(this int64, p_imageCache int64, p_originalImage int64, p_scaleNominatorX int64, p_scaleDenominatorX int64, p_scaleNominatorY int64, p_scaleDenominatorY int64, p_cached int64) int64 {
	var l_imageCache int64 = p_imageCache
	_ = l_imageCache
	var l_originalImage int64 = p_originalImage
	_ = l_originalImage
	var l_scaleNominatorX int64 = p_scaleNominatorX
	_ = l_scaleNominatorX
	var l_scaleDenominatorX int64 = p_scaleDenominatorX
	_ = l_scaleDenominatorX
	var l_scaleNominatorY int64 = p_scaleNominatorY
	_ = l_scaleNominatorY
	var l_scaleDenominatorY int64 = p_scaleDenominatorY
	_ = l_scaleDenominatorY
	var l_cached int64 = p_cached
	_ = l_cached
	return jm_createImage3_8__hOODDDDZZ(this, l_imageCache, l_originalImage, l_scaleNominatorX, l_scaleDenominatorX, l_scaleNominatorY, l_scaleDenominatorY, l_cached, 1)
	return 0
	return 0
}
func ImageScaleUtil__m_createImage3_8__pOODDDDZZ(this int64, p_imageCache int64, p_originalImage int64, p_scaleNominatorX int64, p_scaleDenominatorX int64, p_scaleNominatorY int64, p_scaleDenominatorY int64, p_cached int64, p_mutable int64) int64 {
	var l_imageCache int64 = p_imageCache
	_ = l_imageCache
	var l_originalImage int64 = p_originalImage
	_ = l_originalImage
	var l_scaleNominatorX int64 = p_scaleNominatorX
	_ = l_scaleNominatorX
	var l_scaleDenominatorX int64 = p_scaleDenominatorX
	_ = l_scaleDenominatorX
	var l_scaleNominatorY int64 = p_scaleNominatorY
	_ = l_scaleNominatorY
	var l_scaleDenominatorY int64 = p_scaleDenominatorY
	_ = l_scaleDenominatorY
	var l_cached int64 = p_cached
	_ = l_cached
	var l_mutable int64 = p_mutable
	_ = l_mutable
	var l_scaleX int64 = jd2f(jd((jf(l_scaleNominatorX) / jf(l_scaleDenominatorX))))
	_ = l_scaleX
	var l_scaleY int64 = jd2f(jd((jf(l_scaleNominatorY) / jf(l_scaleDenominatorY))))
	_ = l_scaleY
	return jm_createImage_5__hOODDZ(this, l_imageCache, l_originalImage, l_scaleX, l_scaleY, l_cached)
	return 0
	return 0
}
func ImageScaleUtil__m_createImage_5__pOODDZ(this int64, p_imageCache int64, p_originalImage int64, p_scaleX int64, p_scaleY int64, p_cached int64) int64 {
	var l_imageCache int64 = p_imageCache
	_ = l_imageCache
	var l_originalImage int64 = p_originalImage
	_ = l_originalImage
	var l_scaleX int64 = p_scaleX
	_ = l_scaleX
	var l_scaleY int64 = p_scaleY
	_ = l_scaleY
	var l_cached int64 = p_cached
	_ = l_cached
	var l_originalAndroidImage int64 = l_originalImage
	_ = l_originalAndroidImage
	var l_originalBitmap int64 = jm_getBitmap_0(l_originalAndroidImage)
	_ = l_originalBitmap
	if (jexc != 0) {
		return 0
	}
	var l_width int64 = jr_d2i((jd2f(jd((jf(jd2f(jl2d(jm_getWidth_0(l_originalBitmap)))) * jf(l_scaleX))))))
	_ = l_width
	if (jexc != 0) {
		return 0
	}
	var l_height int64 = jr_d2i((jd2f(jd((jf(jd2f(jl2d(jm_getHeight_0(l_originalBitmap)))) * jf(l_scaleY))))))
	_ = l_height
	if (jexc != 0) {
		return 0
	}
	var l_index int64 = jm_indexOf_1__hO(ImageScaleUtil__uget_imageBasicArrayList(this), l_originalImage)
	_ = l_index
	if (jexc != 0) {
		return 0
	}
	var l_alreadyAvailable int64 = 0
	_ = l_alreadyAvailable
	if jt(jb((l_index >= 0))) {
		var l_scaleX2Float int64 = jm_get_1__hI(ImageScaleUtil__uget_scaleXBasicArrayList(this), l_index)
		_ = l_scaleX2Float
		if (jexc != 0) {
			return 0
		}
		var l_scaleX2 int64 = jm_floatValue_0(l_scaleX2Float)
		_ = l_scaleX2
		if (jexc != 0) {
			return 0
		}
		var l_scaleY2Float int64 = jm_get_1__hI(ImageScaleUtil__uget_scaleYBasicArrayList(this), l_index)
		_ = l_scaleY2Float
		if (jexc != 0) {
			return 0
		}
		var l_scaleY2 int64 = jm_floatValue_0(l_scaleY2Float)
		_ = l_scaleY2
		if (jexc != 0) {
			return 0
		}
		if jt(jb((jt(jb((jf(l_scaleX2) == jf(l_scaleX)))) && jt(jb((jf(l_scaleY2) == jf(l_scaleY))))))) {
			l_alreadyAvailable = 1
		}
	}
	if jt(l_alreadyAvailable) {
		return jm_get_1__hI(ImageScaleUtil__uget_scaledImageBasicArrayList(this), l_index)
	} else {
		var l_scaledImage int64 = jm_getScaledImage_7__hOODDIIZ(this, l_imageCache, l_originalImage, l_scaleX, l_scaleY, l_width, l_height, l_cached)
		_ = l_scaledImage
		if (jexc != 0) {
			return 0
		}
		jm_add_1__hO(ImageScaleUtil__uget_imageBasicArrayList(this), l_originalImage)
		if (jexc != 0) {
			return 0
		}
		jm_add_1__hO(ImageScaleUtil__uget_scaledImageBasicArrayList(this), l_scaledImage)
		if (jexc != 0) {
			return 0
		}
		jm_add_1__hD(ImageScaleUtil__uget_scaleXBasicArrayList(this), l_scaleX)
		if (jexc != 0) {
			return 0
		}
		jm_add_1__hD(ImageScaleUtil__uget_scaleYBasicArrayList(this), l_scaleY)
		if (jexc != 0) {
			return 0
		}
		return l_scaledImage
	}
	return 0
	return 0
}
func ImageScaleUtil__m_getScaledImage_7__pOODDIIZ(this int64, p_imageCache int64, p_originalImage int64, p_scaleX int64, p_scaleY int64, p_width int64, p_height int64, p_cached int64) int64 {
	var l_imageCache int64 = p_imageCache
	_ = l_imageCache
	var l_originalImage int64 = p_originalImage
	_ = l_originalImage
	var l_scaleX int64 = p_scaleX
	_ = l_scaleX
	var l_scaleY int64 = p_scaleY
	_ = l_scaleY
	var l_width int64 = p_width
	_ = l_width
	var l_height int64 = p_height
	_ = l_height
	var l_cached int64 = p_cached
	_ = l_cached
	var l_image int64 = NullImage__sget_NULL_IMAGE()
	_ = l_image
	if jt(l_cached) {
		l_image = jm_get_3__hSII(l_imageCache, jr_classNameOf(this), l_width, l_height)
		if (jexc != 0) {
			return 0
		}
	} else {
		l_image = jm_get_3__hSII(l_imageCache, jgetf_CREATE_IMAGE(ImageScaleUtil__uget_commonStrings(this)), l_width, l_height)
		if (jexc != 0) {
			return 0
		}
	}
	if jt(jm_isMutable_0(l_image)) {
		var l_matrix int64 = Matrix__new_0()
		_ = l_matrix
		if (jexc != 0) {
			return 0
		}
		jm_scale_4__hOODD(this, l_image, l_matrix, l_scaleX, l_scaleY)
		if (jexc != 0) {
			return 0
		}
		jm_drawImage_4__hOIII(jm_getGraphics_0(l_image), l_originalImage, 0, 0, ImageScaleUtil__uget_anchor(this))
		if (jexc != 0) {
			return 0
		}
		return l_image
	} else {
		jthrow(Exception__new_1(jr_literal(&jls_29d57fce40d7, "Not Mutable")))
		if (jexc != 0) {
			return 0
		}
	}
	return 0
	return 0
}
func ImageScaleUtil__m_scale_4__pOODD(this int64, p_image int64, p_matrix int64, p_scaleX int64, p_scaleY int64) int64 {
	var l_image int64 = p_image
	_ = l_image
	var l_matrix int64 = p_matrix
	_ = l_matrix
	var l_scaleX int64 = p_scaleX
	_ = l_scaleX
	var l_scaleY int64 = p_scaleY
	_ = l_scaleY
	jm_setScale_2__hDD(l_matrix, l_scaleX, l_scaleY)
	if (jexc != 0) {
		return 0
	}
	var l_canvas int64 = jm_getCanvas_0((l_image))
	_ = l_canvas
	if (jexc != 0) {
		return 0
	}
	jm_concat_1__hO(l_canvas, l_matrix)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
var jls_29d57fce40d7 int64 = 0

