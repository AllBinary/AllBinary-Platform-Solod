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
// jclass ImagesRatioUtil extends Object
// jfield ImagesRatioUtil logUtil imageUtil
var ImagesRatioUtil__sinit int64 = 0
var ImagesRatioUtil__sv_instance int64 = 0
func ImagesRatioUtil__sget_instance() int64 {
	ImagesRatioUtil__clinit()
	return ImagesRatioUtil__sv_instance
	return 0
}
func ImagesRatioUtil__sset_instance(v int64) int64 {
	ImagesRatioUtil__clinit()
	ImagesRatioUtil__sv_instance = v
	return v
	return 0
}
func ImagesRatioUtil__clinit() int64 {
	if (ImagesRatioUtil__sinit != 0) {
		return 0
	}
	ImagesRatioUtil__sinit = 1
	Object__clinit()
	ImagesRatioUtil__sv_instance = ImagesRatioUtil__new_0()
	return 0
	return 0
}
func ImagesRatioUtil__initFields(this int64) int64 {
	ImagesRatioUtil__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	ImagesRatioUtil__uset_imageUtil(this, ImageUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func ImagesRatioUtil__s_getInstance_0() int64 {
	ImagesRatioUtil__clinit()
	return ImagesRatioUtil__sget_instance()
	return 0
	return 0
}
func ImagesRatioUtil__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	ImagesRatioUtil__initFields(this)
	return 0
	return 0
}
func ImagesRatioUtil__new_0() int64 {
	ImagesRatioUtil__clinit()
	var this int64 = jnew(jcid_ImagesRatioUtil, jsize_ImagesRatioUtil)
	_ = this
	ImagesRatioUtil__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func ImagesRatioUtil__m_isEqual_2__pAI(this int64, p_bufferedImageArray int64, p_totalImages int64) int64 {
	var l_bufferedImageArray int64 = p_bufferedImageArray
	_ = l_bufferedImageArray
	var l_totalImages int64 = p_totalImages
	_ = l_totalImages
	var l_end int64 = l_totalImages
	_ = l_end
	if jt(jb((jr_alen(l_bufferedImageArray) < l_totalImages))) {
		l_end = jr_alen(l_bufferedImageArray)
	}
	var l_ratio int64 = (jd((jf(jl2d(jm_getWidth_0(jr_aget(l_bufferedImageArray, 0)))) / jf(jl2d(jm_getHeight_0(jr_aget(l_bufferedImageArray, 0)))))))
	_ = l_ratio
	if (jexc != 0) {
		return 0
	}
	{
		var l_index int64 = 1
		_ = l_index
		var jfirst_N69540 bool = true
		_ = jfirst_N69540
		for {
			if (!jfirst_N69540) {
				l_index = ji((l_index + 1))
			}
			jfirst_N69540 = false
			if (!jt(jb((l_index < l_end)))) {
				break
			}
			if jt(jb((jf(l_ratio) != jf((jd((jf(jl2d(jm_getWidth_0(jr_aget(l_bufferedImageArray, l_index)))) / jf(jl2d(jm_getHeight_0(jr_aget(l_bufferedImageArray, l_index))))))))))) {
				return 0
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return 1
	return 0
	return 0
}
func ImagesRatioUtil__m_getAverage_2__pAI(this int64, p_bufferedImageArray int64, p_totalImages int64) int64 {
	var l_bufferedImageArray int64 = p_bufferedImageArray
	_ = l_bufferedImageArray
	var l_totalImages int64 = p_totalImages
	_ = l_totalImages
	var l_ratio int64 = jd(0.0)
	_ = l_ratio
	var l_end int64 = l_totalImages
	_ = l_end
	if jt(jb((jr_alen(l_bufferedImageArray) < l_totalImages))) {
		l_end = jr_alen(l_bufferedImageArray)
	}
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N69929 bool = true
		_ = jfirst_N69929
		for {
			if (!jfirst_N69929) {
				l_index = ji((l_index + 1))
			}
			jfirst_N69929 = false
			if (!jt(jb((l_index < l_end)))) {
				break
			}
			l_ratio = jd((jf(l_ratio) + jf((jd((jf(jl2d(jm_getWidth_0(jr_aget(l_bufferedImageArray, l_index)))) / jf(jl2d(jm_getHeight_0(jr_aget(l_bufferedImageArray, l_index))))))))))
			if (jexc != 0) {
				break
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return (jd((jf(l_ratio) / jf(jl2d(l_end)))))
	return 0
	return 0
}
func ImagesRatioUtil__m_fudge_2__pOD(this int64, p_bufferedImage int64, p_ratio int64) int64 {
	var l_bufferedImage int64 = p_bufferedImage
	_ = l_bufferedImage
	var l_ratio int64 = p_ratio
	_ = l_ratio
	var l_imageRatio int64 = (jd((jf(jl2d(jm_getWidth_0(l_bufferedImage))) / jf(jl2d(jm_getHeight_0(l_bufferedImage))))))
	_ = l_imageRatio
	if (jexc != 0) {
		return 0
	}
	var l_point int64 = Point__new_0()
	_ = l_point
	if (jexc != 0) {
		return 0
	}
	var l_newHeight int64 = jm_getHeight_0(l_bufferedImage)
	_ = l_newHeight
	if (jexc != 0) {
		return 0
	}
	var l_newWidth int64 = jm_getWidth_0(l_bufferedImage)
	_ = l_newWidth
	if (jexc != 0) {
		return 0
	}
	if jt(jb((jf(l_ratio) > jf(l_imageRatio)))) {
		l_newWidth = jr_d2i((jd((jf(jl2d(jm_getHeight_0(l_bufferedImage))) * jf(l_ratio)))))
		if (jexc != 0) {
			return 0
		}
		jsetf_x(l_point, jidiv((ji((l_newWidth - jm_getWidth_0(l_bufferedImage)))), 2))
		if (jexc != 0) {
			return 0
		}
	} else {
		l_newHeight = jr_d2i((jd((jf(jl2d(jm_getWidth_0(l_bufferedImage))) / jf(l_ratio)))))
		if (jexc != 0) {
			return 0
		}
		jsetf_y(l_point, jidiv((ji((l_newHeight - jm_getHeight_0(l_bufferedImage)))), 2))
		if (jexc != 0) {
			return 0
		}
	}
	var l_commonLabels int64 = CommonLabels__s_getInstance_0()
	_ = l_commonLabels
	if (jexc != 0) {
		return 0
	}
	jm_putF_3__hSOS(ImagesRatioUtil__uget_logUtil(this), jr_concat(jr_concat(jr_concat(jr_concat(jr_concat(jr_concat(jr_concat(jr_concat(jr_concat(jgetf_WIDTH_LABEL(l_commonLabels), jr_strOfLong(jm_getWidth_0(l_bufferedImage))), jr_literal(&jls_38d213b9fcef, " newWidth: ")), jr_strOfLong(l_newWidth)), jgetf_HEIGHT_LABEL(l_commonLabels)), jr_strOfLong(jm_getHeight_0(l_bufferedImage))), jr_literal(&jls_6a1c3bd82344, " newHeight: ")), jr_strOfLong(l_newHeight)), jr_literal(&jls_fc55ad509f03, " needed ratio: ")), jr_strOfDouble((jd((jf(jl2d(l_newWidth)) / jf(jl2d(l_newHeight))))))), this, jr_literal(&jls_cc8ac9b76bf2, "fudge"))
	if (jexc != 0) {
		return 0
	}
	var l_newBufferedImage int64 = jm_create_2__hII(ImagesRatioUtil__uget_imageUtil(this), l_newWidth, l_newHeight)
	_ = l_newBufferedImage
	if (jexc != 0) {
		return 0
	}
	var l_g int64 = jm_createGraphics_0(l_newBufferedImage)
	_ = l_g
	if (jexc != 0) {
		return 0
	}
	if jt(jb((jgetf_x(l_point) > 0))) {
		var l_firstColumnBufferedImage int64 = jm_getSubimage_4__hIIII(l_bufferedImage, 0, 0, 1, jm_getHeight_0(l_bufferedImage))
		_ = l_firstColumnBufferedImage
		if (jexc != 0) {
			return 0
		}
		var l_lastColumnBufferedImage int64 = jm_getSubimage_4__hIIII(l_bufferedImage, ji((jm_getWidth_0(l_bufferedImage) - 1)), 0, 1, jm_getHeight_0(l_bufferedImage))
		_ = l_lastColumnBufferedImage
		if (jexc != 0) {
			return 0
		}
		jm_putF_3__hSOS(ImagesRatioUtil__uget_logUtil(this), jr_literal(&jls_7c37b511f864, "Draw some columns to fill in gap"), this, jr_literal(&jls_cc8ac9b76bf2, "fudge"))
		if (jexc != 0) {
			return 0
		}
		{
			var l_index int64 = 0
			_ = l_index
			var jfirst_N71318 bool = true
			_ = jfirst_N71318
			for {
				if (!jfirst_N71318) {
					l_index = ji((l_index + 1))
				}
				jfirst_N71318 = false
				if (!jt(jb((l_index < jgetf_x(l_point))))) {
					break
				}
				jm_drawImage_4__hOIIN(l_g, l_firstColumnBufferedImage, l_index, 0, 0)
				if (jexc != 0) {
					break
				}
				jm_drawImage_4__hOIIN(l_g, l_lastColumnBufferedImage, ji((l_newWidth - l_index)), 0, 0)
				if (jexc != 0) {
					break
				}
			}
		}
		if (jexc != 0) {
			return 0
		}
	}
	if jt(jb((jgetf_y(l_point) > 0))) {
		var l_firstRowBufferedImage int64 = jm_getSubimage_4__hIIII(l_bufferedImage, 0, 0, jm_getWidth_0(l_bufferedImage), 1)
		_ = l_firstRowBufferedImage
		if (jexc != 0) {
			return 0
		}
		var l_lastRowBufferedImage int64 = jm_getSubimage_4__hIIII(l_bufferedImage, 0, ji((jm_getHeight_0(l_bufferedImage) - 1)), jm_getWidth_0(l_bufferedImage), 1)
		_ = l_lastRowBufferedImage
		if (jexc != 0) {
			return 0
		}
		jm_putF_3__hSOS(ImagesRatioUtil__uget_logUtil(this), jr_literal(&jls_4346064a0ce5, "Draw some rows to fill in gap"), this, jr_literal(&jls_cc8ac9b76bf2, "fudge"))
		if (jexc != 0) {
			return 0
		}
		{
			var l_index int64 = 0
			_ = l_index
			var jfirst_N71759 bool = true
			_ = jfirst_N71759
			for {
				if (!jfirst_N71759) {
					l_index = ji((l_index + 1))
				}
				jfirst_N71759 = false
				if (!jt(jb((l_index < jgetf_y(l_point))))) {
					break
				}
				jm_drawImage_4__hOIIN(l_g, l_firstRowBufferedImage, 0, l_index, 0)
				if (jexc != 0) {
					break
				}
				jm_drawImage_4__hOIIN(l_g, l_lastRowBufferedImage, 0, ji((l_newHeight - l_index)), 0)
				if (jexc != 0) {
					break
				}
			}
		}
		if (jexc != 0) {
			return 0
		}
	}
	jm_drawImage_6__hOIIIIN(l_g, l_bufferedImage, jgetf_x(l_point), jgetf_y(l_point), jm_getWidth_0(l_bufferedImage), jm_getHeight_0(l_bufferedImage), 0)
	if (jexc != 0) {
		return 0
	}
	return l_newBufferedImage
	return 0
	return 0
}
func ImagesRatioUtil__m_fudge_3__pAID(this int64, p_bufferedImageArray int64, p_totalImages int64, p_ratio int64) int64 {
	var l_bufferedImageArray int64 = p_bufferedImageArray
	_ = l_bufferedImageArray
	var l_totalImages int64 = p_totalImages
	_ = l_totalImages
	var l_ratio int64 = p_ratio
	_ = l_ratio
	var l_end int64 = l_totalImages
	_ = l_end
	if jt(jb((jr_alen(l_bufferedImageArray) < l_totalImages))) {
		l_end = jr_alen(l_bufferedImageArray)
	}
	var l_fudgedBufferedImageArray int64 = jr_newArray(l_end)
	_ = l_fudgedBufferedImageArray
	if (jexc != 0) {
		return 0
	}
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N72304 bool = true
		_ = jfirst_N72304
		for {
			if (!jfirst_N72304) {
				l_index = ji((l_index + 1))
			}
			jfirst_N72304 = false
			if (!jt(jb((l_index < l_end)))) {
				break
			}
			jr_aset(l_fudgedBufferedImageArray, l_index, ImagesRatioUtil__u_fudge_2__hOD(this, jr_aget(l_bufferedImageArray, l_index), l_ratio))
			if (jexc != 0) {
				break
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return l_fudgedBufferedImageArray
	return 0
	return 0
}
var jls_38d213b9fcef int64 = 0
var jls_6a1c3bd82344 int64 = 0
var jls_fc55ad509f03 int64 = 0
var jls_cc8ac9b76bf2 int64 = 0
var jls_7c37b511f864 int64 = 0
var jls_4346064a0ce5 int64 = 0

