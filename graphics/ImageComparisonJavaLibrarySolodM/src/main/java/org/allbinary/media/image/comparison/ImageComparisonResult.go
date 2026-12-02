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
// jpackage org.allbinary.media.image.comparison
// jclass ImageComparisonResult extends Object
// jfield ImageComparisonResult logUtil commonStrings bufferedImages name isSameHeight isSameWidth imageHeight imageWidth nonMatchingPixelVector frameOne frameTwo pixelsThatMatch pixelsIgnored tolerance matchingPercent
var ImageComparisonResult__sinit int64 = 0
func ImageComparisonResult__clinit() int64 {
	if (ImageComparisonResult__sinit != 0) {
		return 0
	}
	ImageComparisonResult__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func ImageComparisonResult__initFields(this int64) int64 {
	ImageComparisonResult__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	ImageComparisonResult__uset_commonStrings(this, CommonStrings__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	ImageComparisonResult__uset_bufferedImages(this, jr_newArray(2))
	if (jexc != 0) {
		return 0
	}
	ImageComparisonResult__uset_matchingPercent(this, jd2f(jl2d(((-1)))))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func ImageComparisonResult__init_6(this int64, p_name int64, p_bufferedImage int64, p_bufferedImage2 int64, p_frameOne int64, p_frameTwo int64, p_tolerance int64) int64 {
	var l_name int64 = p_name
	_ = l_name
	var l_bufferedImage int64 = p_bufferedImage
	_ = l_bufferedImage
	var l_bufferedImage2 int64 = p_bufferedImage2
	_ = l_bufferedImage2
	var l_frameOne int64 = p_frameOne
	_ = l_frameOne
	var l_frameTwo int64 = p_frameTwo
	_ = l_frameTwo
	var l_tolerance int64 = p_tolerance
	_ = l_tolerance
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	ImageComparisonResult__initFields(this)
	ImageComparisonResult__uset_name(this, l_name)
	ImageComparisonResult__uset_nonMatchingPixelVector(this, BasicArrayListD__new_0())
	if (jexc != 0) {
		return 0
	}
	jr_aset(ImageComparisonResult__uget_bufferedImages(this), 0, l_bufferedImage)
	if (jexc != 0) {
		return 0
	}
	jr_aset(ImageComparisonResult__uget_bufferedImages(this), 1, l_bufferedImage2)
	if (jexc != 0) {
		return 0
	}
	ImageComparisonResult__uset_frameOne(this, l_frameOne)
	ImageComparisonResult__uset_frameTwo(this, l_frameTwo)
	jm_setTolerance_1__hI(this, 0)
	if (jexc != 0) {
		return 0
	}
	var l_imageHeight int64 = jm_getHeight_0(l_bufferedImage)
	_ = l_imageHeight
	if (jexc != 0) {
		return 0
	}
	var l_imageWidth int64 = jm_getWidth_0(l_bufferedImage)
	_ = l_imageWidth
	if (jexc != 0) {
		return 0
	}
	if jt(jb((jm_getHeight_0(l_bufferedImage) != jm_getHeight_0(l_bufferedImage2)))) {
		ImageComparisonResult__uset_isSameHeight(this, 0)
		if jt(jb((l_imageHeight > jm_getHeight_0(l_bufferedImage2)))) {
			l_imageHeight = jm_getHeight_0(l_bufferedImage2)
			if (jexc != 0) {
				return 0
			}
		}
	} else {
		ImageComparisonResult__uset_isSameHeight(this, 1)
	}
	if jt(jb((jm_getWidth_0(l_bufferedImage) != jm_getWidth_0(l_bufferedImage2)))) {
		ImageComparisonResult__uset_isSameWidth(this, 0)
		if jt(jb((l_imageWidth > jm_getWidth_0(l_bufferedImage2)))) {
			l_imageWidth = jm_getWidth_0(l_bufferedImage2)
			if (jexc != 0) {
				return 0
			}
		}
	} else {
		ImageComparisonResult__uset_isSameWidth(this, 1)
	}
	ImageComparisonResult__uset_imageWidth(this, l_imageWidth)
	ImageComparisonResult__uset_imageHeight(this, l_imageHeight)
	if jt(jb((jt(jnot(ImageComparisonResult__uget_isSameWidth(this))) || jt(jnot(ImageComparisonResult__uget_isSameHeight(this)))))) {
		var l_imageUtil int64 = ImageUtil__s_getInstance_0()
		_ = l_imageUtil
		if (jexc != 0) {
			return 0
		}
		jm_putF_3__hSOS(ImageComparisonResult__uget_logUtil(this), jr_literal(&jls_c1c36ca04a13, "Images were not the same size? Most likely a resolution change."), this, jgetf_CONSTRUCTOR(ImageComparisonResult__uget_commonStrings(this)))
		if (jexc != 0) {
			return 0
		}
		jm_putF_3__hSOS(ImageComparisonResult__uget_logUtil(this), jr_concat(jr_literal(&jls_73dd3a162ce2, "1: "), jm_toString_1__hO(l_imageUtil, l_bufferedImage)), this, jgetf_CONSTRUCTOR(ImageComparisonResult__uget_commonStrings(this)))
		if (jexc != 0) {
			return 0
		}
		jm_putF_3__hSOS(ImageComparisonResult__uget_logUtil(this), jr_concat(jr_literal(&jls_ffe589d62470, "2: "), jm_toString_1__hO(l_imageUtil, l_bufferedImage2)), this, jgetf_CONSTRUCTOR(ImageComparisonResult__uget_commonStrings(this)))
		if (jexc != 0) {
			return 0
		}
	}
	return 0
	return 0
}
func ImageComparisonResult__new_6(p_name int64, p_bufferedImage int64, p_bufferedImage2 int64, p_frameOne int64, p_frameTwo int64, p_tolerance int64) int64 {
	ImageComparisonResult__clinit()
	var this int64 = jnew(jcid_ImageComparisonResult, jsize_ImageComparisonResult)
	_ = this
	ImageComparisonResult__init_6(this, p_name, p_bufferedImage, p_bufferedImage2, p_frameOne, p_frameTwo, p_tolerance)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func ImageComparisonResult__m_getMatchingPercent_0(this int64) int64 {
	if jt(jb((jf(ImageComparisonResult__uget_matchingPercent(this)) == jf(jd2f(jl2d(((-1)))))))) {
		ImageComparisonResult__uset_matchingPercent(this, jd2f(jd((jf(jd2f(jl2d(ImageComparisonResult__uget_pixelsThatMatch(this)))) / jf(jd2f(jl2d((ji((ImageComparisonResult__uget_imageWidth(this) * ImageComparisonResult__uget_imageHeight(this)))))))))))
	}
	return ImageComparisonResult__uget_matchingPercent(this)
	return 0
	return 0
}
func ImageComparisonResult__m_add_1__pO(this int64, p_pixel int64) int64 {
	var l_pixel int64 = p_pixel
	_ = l_pixel
	jm_add_1__hO(ImageComparisonResult__uget_nonMatchingPixelVector(this), l_pixel)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func ImageComparisonResult__m_getNonMatchingPixelVector_0(this int64) int64 {
	return ImageComparisonResult__uget_nonMatchingPixelVector(this)
	return 0
	return 0
}
func ImageComparisonResult__m_toString_0(this int64) int64 {
	return jm_toString_0(jm_appendfloat_1__hD(jm_append_1__hS(jm_appendint_1__hI(jm_append_1__hS(jm_appendint_1__hI(jm_append_1__hS(jm_appendint_1__hI(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(StringMaker__new_0(), jr_literal(&jls_c4c2c9b25db7, "ImageComparisonInfo: ")), ImageComparisonResult__uget_name(this)), jr_literal(&jls_4dfd98dc9995, " Number Of Matching Pixels: ")), ImageComparisonResult__uget_pixelsThatMatch(this)), jr_literal(&jls_75721000658b, "\x0aNumber Of Non-Matching Pixels: ")), jm_size_0(jm_getNonMatchingPixelVector_0(this))), jr_literal(&jls_6181a12f093b, "\x0aNumber Of Pixels Ignored: ")), ImageComparisonResult__uget_pixelsIgnored(this)), jr_literal(&jls_24f3c8e8da08, "\x0aMatching Percentage: ")), jm_getMatchingPercent_0(this)))
	return 0
	return 0
}
func ImageComparisonResult__m_getBufferedImages_0(this int64) int64 {
	return ImageComparisonResult__uget_bufferedImages(this)
	return 0
	return 0
}
func ImageComparisonResult__m_getTolerance_0(this int64) int64 {
	return ImageComparisonResult__uget_tolerance(this)
	return 0
	return 0
}
func ImageComparisonResult__m_setTolerance_1__pI(this int64, p_tolerance int64) int64 {
	var l_tolerance int64 = p_tolerance
	_ = l_tolerance
	ImageComparisonResult__uset_tolerance(this, l_tolerance)
	return 0
	return 0
}
func ImageComparisonResult__m_getFrameOne_0(this int64) int64 {
	return ImageComparisonResult__uget_frameOne(this)
	return 0
	return 0
}
func ImageComparisonResult__m_getFrameTwo_0(this int64) int64 {
	return ImageComparisonResult__uget_frameTwo(this)
	return 0
	return 0
}
var jls_c1c36ca04a13 int64 = 0
var jls_73dd3a162ce2 int64 = 0
var jls_ffe589d62470 int64 = 0
var jls_c4c2c9b25db7 int64 = 0
var jls_4dfd98dc9995 int64 = 0
var jls_75721000658b int64 = 0
var jls_6181a12f093b int64 = 0
var jls_24f3c8e8da08 int64 = 0

