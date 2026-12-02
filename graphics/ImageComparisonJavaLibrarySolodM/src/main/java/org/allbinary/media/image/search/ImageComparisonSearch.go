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
// jpackage org.allbinary.media.image.search
// jclass ImageComparisonSearch extends Object
// jfield ImageComparisonSearch logUtil commonStrings isSameHeight isSameWidth pixelsThatMatch pixelsIgnored imageHeight imageWidth tolerance nonMatchingPixelVector bufferedImages matchingPercent
var ImageComparisonSearch__sinit int64 = 0
func ImageComparisonSearch__clinit() int64 {
	if (ImageComparisonSearch__sinit != 0) {
		return 0
	}
	ImageComparisonSearch__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func ImageComparisonSearch__initFields(this int64) int64 {
	ImageComparisonSearch__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	ImageComparisonSearch__uset_commonStrings(this, CommonStrings__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	ImageComparisonSearch__uset_matchingPercent(this, jd2f(jl2d(((-1)))))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func ImageComparisonSearch__init_3(this int64, p_bufferedImage int64, p_bufferedImage2 int64, p_tolerance int64) int64 {
	var l_bufferedImage int64 = p_bufferedImage
	_ = l_bufferedImage
	var l_bufferedImage2 int64 = p_bufferedImage2
	_ = l_bufferedImage2
	var l_tolerance int64 = p_tolerance
	_ = l_tolerance
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	ImageComparisonSearch__initFields(this)
	ImageComparisonSearch__uset_nonMatchingPixelVector(this, BasicArrayListD__new_0())
	if (jexc != 0) {
		return 0
	}
	jm_setBufferedImages_1__hA(this, jr_newArray(2))
	if (jexc != 0) {
		return 0
	}
	jr_aset(jm_getBufferedImages_0(this), 0, l_bufferedImage)
	if (jexc != 0) {
		return 0
	}
	jr_aset(jm_getBufferedImages_0(this), 1, l_bufferedImage2)
	if (jexc != 0) {
		return 0
	}
	ImageComparisonSearch__uset_imageHeight(this, jm_getHeight_0(l_bufferedImage))
	if (jexc != 0) {
		return 0
	}
	ImageComparisonSearch__uset_imageWidth(this, jm_getWidth_0(l_bufferedImage))
	if (jexc != 0) {
		return 0
	}
	if jt(jb((jm_getHeight_0(l_bufferedImage) != jm_getHeight_0(l_bufferedImage2)))) {
		ImageComparisonSearch__uset_isSameHeight(this, 0)
		if jt(jb((ImageComparisonSearch__uget_imageHeight(this) > jm_getHeight_0(l_bufferedImage2)))) {
			ImageComparisonSearch__uset_imageHeight(this, jm_getHeight_0(l_bufferedImage2))
			if (jexc != 0) {
				return 0
			}
		}
	} else {
		ImageComparisonSearch__uset_isSameHeight(this, 1)
	}
	if jt(jb((jm_getWidth_0(l_bufferedImage) != jm_getWidth_0(l_bufferedImage2)))) {
		ImageComparisonSearch__uset_isSameWidth(this, 0)
		if jt(jb((ImageComparisonSearch__uget_imageWidth(this) > jm_getWidth_0(l_bufferedImage2)))) {
			ImageComparisonSearch__uset_imageWidth(this, jm_getWidth_0(l_bufferedImage2))
			if (jexc != 0) {
				return 0
			}
		}
	} else {
		ImageComparisonSearch__uset_isSameWidth(this, 1)
	}
	if jt(jb((jt(jnot(ImageComparisonSearch__uget_isSameWidth(this))) || jt(jnot(ImageComparisonSearch__uget_isSameHeight(this)))))) {
		var l_imageUtil int64 = ImageUtil__s_getInstance_0()
		_ = l_imageUtil
		if (jexc != 0) {
			return 0
		}
		jm_putF_3__hSOS(ImageComparisonSearch__uget_logUtil(this), jr_literal(&jls_c1c36ca04a13, "Images were not the same size? Most likely a resolution change."), this, jgetf_CONSTRUCTOR(ImageComparisonSearch__uget_commonStrings(this)))
		if (jexc != 0) {
			return 0
		}
		jm_putF_3__hSOS(ImageComparisonSearch__uget_logUtil(this), jr_concat(jr_literal(&jls_73dd3a162ce2, "1: "), jm_toString_1__hO(l_imageUtil, l_bufferedImage)), this, jgetf_CONSTRUCTOR(ImageComparisonSearch__uget_commonStrings(this)))
		if (jexc != 0) {
			return 0
		}
		jm_putF_3__hSOS(ImageComparisonSearch__uget_logUtil(this), jr_concat(jr_literal(&jls_ffe589d62470, "2: "), jm_toString_1__hO(l_imageUtil, l_bufferedImage2)), this, jgetf_CONSTRUCTOR(ImageComparisonSearch__uget_commonStrings(this)))
		if (jexc != 0) {
			return 0
		}
	}
	return 0
	return 0
}
func ImageComparisonSearch__new_3(p_bufferedImage int64, p_bufferedImage2 int64, p_tolerance int64) int64 {
	ImageComparisonSearch__clinit()
	var this int64 = jnew(jcid_ImageComparisonSearch, jsize_ImageComparisonSearch)
	_ = this
	ImageComparisonSearch__init_3(this, p_bufferedImage, p_bufferedImage2, p_tolerance)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func ImageComparisonSearch__m_getMatchingPercent_0(this int64) int64 {
	if jt(jb((jf(ImageComparisonSearch__uget_matchingPercent(this)) == jf(jd2f(jl2d(((-1)))))))) {
		ImageComparisonSearch__uset_matchingPercent(this, jd2f(jd((jf(jd2f(jl2d(ImageComparisonSearch__uget_pixelsThatMatch(this)))) / jf(jd2f(jl2d((ji((ImageComparisonSearch__uget_imageWidth(this) * ImageComparisonSearch__uget_imageHeight(this)))))))))))
	}
	return ImageComparisonSearch__uget_matchingPercent(this)
	return 0
	return 0
}
func ImageComparisonSearch__m_add_1__pO(this int64, p_pixel int64) int64 {
	var l_pixel int64 = p_pixel
	_ = l_pixel
	jm_add_1__hO(ImageComparisonSearch__uget_nonMatchingPixelVector(this), l_pixel)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func ImageComparisonSearch__m_getNonMatchingPixelVector_0(this int64) int64 {
	return ImageComparisonSearch__uget_nonMatchingPixelVector(this)
	return 0
	return 0
}
func ImageComparisonSearch__m_toString_0(this int64) int64 {
	return jr_concat(jr_concat(jr_concat(jr_concat(jr_concat(jr_concat(jr_concat(jr_concat(jr_literal(&jls_c4c2c9b25db7, "ImageComparisonInfo: "), jr_literal(&jls_4dfd98dc9995, " Number Of Matching Pixels: ")), jr_strOfLong(ImageComparisonSearch__uget_pixelsThatMatch(this))), jr_literal(&jls_75721000658b, "\x0aNumber Of Non-Matching Pixels: ")), jr_strOfLong(jm_size_0(jm_getNonMatchingPixelVector_0(this)))), jr_literal(&jls_6181a12f093b, "\x0aNumber Of Pixels Ignored: ")), jr_strOfLong(ImageComparisonSearch__uget_pixelsIgnored(this))), jr_literal(&jls_24f3c8e8da08, "\x0aMatching Percentage: ")), jr_strOfFloat(jm_getMatchingPercent_0(this)))
	return 0
	return 0
}
func ImageComparisonSearch__m_getBufferedImages_0(this int64) int64 {
	return ImageComparisonSearch__uget_bufferedImages(this)
	return 0
	return 0
}
func ImageComparisonSearch__m_setBufferedImages_1__pA(this int64, p_bufferedImages int64) int64 {
	var l_bufferedImages int64 = p_bufferedImages
	_ = l_bufferedImages
	ImageComparisonSearch__uset_bufferedImages(this, l_bufferedImages)
	return 0
	return 0
}
func ImageComparisonSearch__m_getTolerance_0(this int64) int64 {
	return ImageComparisonSearch__uget_tolerance(this)
	return 0
	return 0
}
func ImageComparisonSearch__m_setTolerance_1__pI(this int64, p_tolerance int64) int64 {
	var l_tolerance int64 = p_tolerance
	_ = l_tolerance
	ImageComparisonSearch__uset_tolerance(this, l_tolerance)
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

