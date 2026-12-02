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
// jpackage org.allbinary.media.image.analysis
// jclass ImageAnalysis extends Object
// jfield ImageAnalysis logUtil
var ImageAnalysis__sinit int64 = 0
var ImageAnalysis__sv_instance int64 = 0
func ImageAnalysis__sget_instance() int64 {
	ImageAnalysis__clinit()
	return ImageAnalysis__sv_instance
	return 0
}
func ImageAnalysis__sset_instance(v int64) int64 {
	ImageAnalysis__clinit()
	ImageAnalysis__sv_instance = v
	return v
	return 0
}
func ImageAnalysis__clinit() int64 {
	if (ImageAnalysis__sinit != 0) {
		return 0
	}
	ImageAnalysis__sinit = 1
	Object__clinit()
	ImageAnalysis__sv_instance = ImageAnalysis__new_0()
	return 0
	return 0
}
func ImageAnalysis__initFields(this int64) int64 {
	ImageAnalysis__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func ImageAnalysis__s_getInstance_0() int64 {
	ImageAnalysis__clinit()
	return ImageAnalysis__sget_instance()
	return 0
	return 0
}
func ImageAnalysis__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	ImageAnalysis__initFields(this)
	return 0
	return 0
}
func ImageAnalysis__new_0() int64 {
	ImageAnalysis__clinit()
	var this int64 = jnew(jcid_ImageAnalysis, jsize_ImageAnalysis)
	_ = this
	ImageAnalysis__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func ImageAnalysis__m_process_2__pAO(this int64, p_bufferedImageArray int64, p_colorRangeInterface int64) int64 {
	var l_bufferedImageArray int64 = p_bufferedImageArray
	_ = l_bufferedImageArray
	var l_colorRangeInterface int64 = p_colorRangeInterface
	_ = l_colorRangeInterface
	var l_commonStrings int64 = CommonStrings__s_getInstance_0()
	_ = l_commonStrings
	if (jexc != 0) {
		return 0
	}
	jm_putF_3__hSOS(ImageAnalysis__uget_logUtil(this), jr_concat(jgetf_START(CommonLabels__s_getInstance_0()), jm_toString_0(l_colorRangeInterface)), this, jgetf_PROCESS(l_commonStrings))
	if (jexc != 0) {
		return 0
	}
	var l_imageAnalysisResultsArray int64 = jr_newArray(jr_alen(l_bufferedImageArray))
	_ = l_imageAnalysisResultsArray
	if (jexc != 0) {
		return 0
	}
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N69377 bool = true
		_ = jfirst_N69377
		for {
			if (!jfirst_N69377) {
				l_index = ji((l_index + 1))
			}
			jfirst_N69377 = false
			if (!jt(jb((l_index < jr_alen(l_bufferedImageArray))))) {
				break
			}
			jr_aset(l_imageAnalysisResultsArray, l_index, ImageAnalysis__s_process_2__hOO(jr_aget(l_bufferedImageArray, l_index), l_colorRangeInterface))
			if (jexc != 0) {
				break
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return l_imageAnalysisResultsArray
	return 0
	return 0
}
func ImageAnalysis__s_process_2__pOO(p_bufferedImage int64, p_colorRangeInterface int64) int64 {
	ImageAnalysis__clinit()
	var l_bufferedImage int64 = p_bufferedImage
	_ = l_bufferedImage
	var l_colorRangeInterface int64 = p_colorRangeInterface
	_ = l_colorRangeInterface
	var l_imageAnalysisResults int64 = ImageAnalysisResults__new_0()
	_ = l_imageAnalysisResults
	if (jexc != 0) {
		return 0
	}
	var l_redTotal int64 = 0
	_ = l_redTotal
	var l_greenTotal int64 = 0
	_ = l_greenTotal
	var l_blueTotal int64 = 0
	_ = l_blueTotal
	{
		var l_indexY int64 = 0
		_ = l_indexY
		var jfirst_N69755 bool = true
		_ = jfirst_N69755
		for {
			if (!jfirst_N69755) {
				l_indexY = ji((l_indexY + 1))
			}
			jfirst_N69755 = false
			if (!jt(jb((l_indexY < jm_getHeight_0(l_bufferedImage))))) {
				break
			}
			{
				var l_indexX int64 = 0
				_ = l_indexX
				var jfirst_N69763 bool = true
				_ = jfirst_N69763
				for {
					if (!jfirst_N69763) {
						l_indexX = ji((l_indexX + 1))
					}
					jfirst_N69763 = false
					if (!jt(jb((l_indexX < jm_getWidth_0(l_bufferedImage))))) {
						break
					}
					var l_keyInteger int64 = Integer__s_valueOf_1__hU(jm_getRGB_2__hII(l_bufferedImage, l_indexX, l_indexY))
					_ = l_keyInteger
					if (jexc != 0) {
						break
					}
					var l_colorCacheable int64 = jm_get_1__hO(ColorCacheFactory__s_getInstance_0(), l_keyInteger)
					_ = l_colorCacheable
					if (jexc != 0) {
						break
					}
					var l_color int64 = jm_getColor_0(l_colorCacheable)
					_ = l_color
					if (jexc != 0) {
						break
					}
					ImageAnalysis__s_processColorRangeResults_3__hOOO(l_imageAnalysisResults, l_colorRangeInterface, l_color)
					if (jexc != 0) {
						break
					}
					ImageAnalysis__s_processImageColorResults_3__hUOO(jm_getImageColorResults_0(l_imageAnalysisResults), l_colorRangeInterface, l_color)
					if (jexc != 0) {
						break
					}
					l_redTotal = jladd(l_redTotal, jm_getRed_0(l_color))
					if (jexc != 0) {
						break
					}
					l_greenTotal = jladd(l_greenTotal, jm_getGreen_0(l_color))
					if (jexc != 0) {
						break
					}
					l_blueTotal = jladd(l_blueTotal, jm_getBlue_0(l_color))
					if (jexc != 0) {
						break
					}
				}
			}
			if (jexc != 0) {
				break
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	var l_totalPixels int64 = jm_getTotalPixelsChecked_0(jm_getImageColorRangeResults_0(l_imageAnalysisResults))
	_ = l_totalPixels
	if (jexc != 0) {
		return 0
	}
	var l_colorAverage int64 = jm_getColorAverage_0(jm_getImageColorResults_0(l_imageAnalysisResults))
	_ = l_colorAverage
	if (jexc != 0) {
		return 0
	}
	jm_setAvgRed_1__hD(l_colorAverage, jd2f(jd((jf(jd2f(jl2d(l_redTotal))) / jf(jd2f(jl2d(l_totalPixels)))))))
	if (jexc != 0) {
		return 0
	}
	jm_setAvgGreen_1__hD(l_colorAverage, jd2f(jd((jf(jd2f(jl2d(l_greenTotal))) / jf(jd2f(jl2d(l_totalPixels)))))))
	if (jexc != 0) {
		return 0
	}
	jm_setAvgBlue_1__hD(l_colorAverage, jd2f(jd((jf(jd2f(jl2d(l_blueTotal))) / jf(jd2f(jl2d(l_totalPixels)))))))
	if (jexc != 0) {
		return 0
	}
	return l_imageAnalysisResults
	return 0
	return 0
}
func ImageAnalysis__s_processColorRangeResults_3__pOOO(p_imageAnalysisResults int64, p_colorRangeInterface int64, p_color int64) int64 {
	ImageAnalysis__clinit()
	var l_imageAnalysisResults int64 = p_imageAnalysisResults
	_ = l_imageAnalysisResults
	var l_colorRangeInterface int64 = p_colorRangeInterface
	_ = l_colorRangeInterface
	var l_color int64 = p_color
	_ = l_color
	if jt(jm_isInRange_1__hO(l_colorRangeInterface, l_color)) {
		jm_addMatchingPixelsChecked_0(jm_getImageColorRangeResults_0(l_imageAnalysisResults))
		if (jexc != 0) {
			return 0
		}
	} else {
	}
	jm_addTotalPixelsChecked_0(jm_getImageColorRangeResults_0(l_imageAnalysisResults))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func ImageAnalysis__s_processImageColorResults_3__pOOO(p_imageColorResults int64, p_colorRangeInterface int64, p_color int64) int64 {
	ImageAnalysis__clinit()
	var l_imageColorResults int64 = p_imageColorResults
	_ = l_imageColorResults
	var l_colorRangeInterface int64 = p_colorRangeInterface
	_ = l_colorRangeInterface
	var l_color int64 = p_color
	_ = l_color
	if jt(jb((jm_getRed_0(l_color) < jm_getMinRed_0(jm_getColorRange_0(l_imageColorResults))))) {
		jm_setMinRed_1__hI(jm_getColorRange_0(l_imageColorResults), jm_getRed_0(l_color))
		if (jexc != 0) {
			return 0
		}
	}
	if jt(jb((jm_getGreen_0(l_color) < jm_getMinGreen_0(jm_getColorRange_0(l_imageColorResults))))) {
		jm_setMinGreen_1__hI(jm_getColorRange_0(l_imageColorResults), jm_getGreen_0(l_color))
		if (jexc != 0) {
			return 0
		}
	}
	if jt(jb((jm_getBlue_0(l_color) < jm_getMinBlue_0(jm_getColorRange_0(l_imageColorResults))))) {
		jm_setMinBlue_1__hI(jm_getColorRange_0(l_imageColorResults), jm_getBlue_0(l_color))
		if (jexc != 0) {
			return 0
		}
	}
	if jt(jb((jm_getRed_0(l_color) > jm_getMaxRed_0(jm_getColorRange_0(l_imageColorResults))))) {
		jm_setMaxRed_1__hI(jm_getColorRange_0(l_imageColorResults), jm_getRed_0(l_color))
		if (jexc != 0) {
			return 0
		}
	}
	if jt(jb((jm_getGreen_0(l_color) > jm_getMaxGreen_0(jm_getColorRange_0(l_imageColorResults))))) {
		jm_setMaxGreen_1__hI(jm_getColorRange_0(l_imageColorResults), jm_getGreen_0(l_color))
		if (jexc != 0) {
			return 0
		}
	}
	if jt(jb((jm_getBlue_0(l_color) > jm_getMaxBlue_0(jm_getColorRange_0(l_imageColorResults))))) {
		jm_setMaxBlue_1__hI(jm_getColorRange_0(l_imageColorResults), jm_getBlue_0(l_color))
		if (jexc != 0) {
			return 0
		}
	}
	return 0
	return 0
}

