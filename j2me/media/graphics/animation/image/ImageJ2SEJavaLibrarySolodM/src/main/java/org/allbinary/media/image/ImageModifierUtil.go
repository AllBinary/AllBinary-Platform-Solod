//
// * 
// * AllBinary Open License Version 1 
// * Copyright (c) 2022 AllBinary 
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
// jclass ImageModifierUtil extends Object
// jfield ImageModifierUtil imageUtil colorArray
var ImageModifierUtil__sinit int64 = 0
var ImageModifierUtil__sv_instance int64 = 0
func ImageModifierUtil__sget_instance() int64 {
	ImageModifierUtil__clinit()
	return ImageModifierUtil__sv_instance
	return 0
}
func ImageModifierUtil__sset_instance(v int64) int64 {
	ImageModifierUtil__clinit()
	ImageModifierUtil__sv_instance = v
	return v
	return 0
}
func ImageModifierUtil__clinit() int64 {
	if (ImageModifierUtil__sinit != 0) {
		return 0
	}
	ImageModifierUtil__sinit = 1
	Object__clinit()
	ImageModifierUtil__sv_instance = ImageModifierUtil__new_0()
	return 0
	return 0
}
func ImageModifierUtil__initFields(this int64) int64 {
	ImageModifierUtil__uset_imageUtil(this, ImageUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	ImageModifierUtil__uset_colorArray(this, jr_newArray(1))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func ImageModifierUtil__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return ImageModifierUtil__initFields(this)
	return 0
}
func ImageModifierUtil__new_0() int64 {
	ImageModifierUtil__clinit()
	var this int64 = jnew(jcid_ImageModifierUtil, jsize_ImageModifierUtil)
	_ = this
	ImageModifierUtil__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func ImageModifierUtil__s_getInstanceOrCreate_0() int64 {
	ImageModifierUtil__clinit()
	return ImageModifierUtil__sget_instance()
	return 0
	return 0
}
func ImageModifierUtil__m_setBasicColorP_1__pO(this int64, p_basicColor int64) int64 {
	var l_basicColor int64 = p_basicColor
	_ = l_basicColor
	return 0
	return 0
}
func ImageModifierUtil__m_setColor_4__pOOIO(this int64, p_unusedOriginalImage int64, p_image int64, p_imageIndex int64, p_basicColor int64) int64 {
	var l_unusedOriginalImage int64 = p_unusedOriginalImage
	_ = l_unusedOriginalImage
	var l_image int64 = p_image
	_ = l_image
	var l_imageIndex int64 = p_imageIndex
	_ = l_imageIndex
	var l_basicColor int64 = p_basicColor
	_ = l_basicColor
	var l_newBufferedImage int64 = jm_getBufferedImage_1__hO(ImageModifierUtil__uget_imageUtil(this), l_image)
	_ = l_newBufferedImage
	if (jexc != 0) {
		return 0
	}
	var l_r int64 = jgetf_red(l_basicColor)
	_ = l_r
	var l_g int64 = jgetf_green(l_basicColor)
	_ = l_g
	var l_b int64 = jgetf_blue(l_basicColor)
	_ = l_b
	var l_width int64 = jm_getWidth_0(l_image)
	_ = l_width
	if (jexc != 0) {
		return 0
	}
	var l_height int64 = jm_getHeight_0(l_image)
	_ = l_height
	if (jexc != 0) {
		return 0
	}
	var l_colorModel int64 = 0
	_ = l_colorModel
	var l_dataElements int64 = 0
	_ = l_dataElements
	var l_ax int64 = 0
	_ = l_ax
	var l_rx int64 = 0
	_ = l_rx
	var l_gx int64 = 0
	_ = l_gx
	var l_bx int64 = 0
	_ = l_bx
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N72282 bool = true
		_ = jfirst_N72282
		for {
			if (!jfirst_N72282) {
				l_index = ji((l_index + 1))
			}
			jfirst_N72282 = false
			if (!jt(jb((l_index < l_width)))) {
				break
			}
			{
				var l_index2 int64 = 0
				_ = l_index2
				var jfirst_N72290 bool = true
				_ = jfirst_N72290
				for {
					if (!jfirst_N72290) {
						l_index2 = ji((l_index2 + 1))
					}
					jfirst_N72290 = false
					if (!jt(jb((l_index2 < l_height)))) {
						break
					}
					l_colorModel = jm_getColorModel_0(l_newBufferedImage)
					if (jexc != 0) {
						break
					}
					l_dataElements = jm_getDataElements_3__hIIN(jm_getRaster_0(l_newBufferedImage), l_index, l_index2, 0)
					if (jexc != 0) {
						break
					}
					l_ax = jm_getAlpha_1__hO(l_colorModel, l_dataElements)
					if (jexc != 0) {
						break
					}
					l_rx = jm_getRed_1__hO(l_colorModel, l_dataElements)
					if (jexc != 0) {
						break
					}
					l_gx = jm_getGreen_1__hO(l_colorModel, l_dataElements)
					if (jexc != 0) {
						break
					}
					l_bx = jm_getBlue_1__hO(l_colorModel, l_dataElements)
					if (jexc != 0) {
						break
					}
					if jt(jb((jt(jb((jt(jb((l_rx != 0))) || jt(jb((l_gx != 0)))))) || jt(jb((l_bx != 0)))))) {
						jm_setRGB_3__hIII(l_newBufferedImage, l_index, l_index2, (((((((jishl(l_ax, 24)) | (jishl(l_r, 16)))) | (jishl(l_g, 8)))) | (l_b))))
						if (jexc != 0) {
							break
						}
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
	return 0
	return 0
}
func ImageModifierUtil__m_changeColor_4__pOOIO(this int64, p_unusedOriginalImage int64, p_image int64, p_imageIndex int64, p_basicColor int64) int64 {
	var l_unusedOriginalImage int64 = p_unusedOriginalImage
	_ = l_unusedOriginalImage
	var l_image int64 = p_image
	_ = l_image
	var l_imageIndex int64 = p_imageIndex
	_ = l_imageIndex
	var l_basicColor int64 = p_basicColor
	_ = l_basicColor
	var l_newBufferedImage int64 = jm_getBufferedImage_1__hO(ImageModifierUtil__uget_imageUtil(this), l_image)
	_ = l_newBufferedImage
	if (jexc != 0) {
		return 0
	}
	var l_MAX int64 = jd(255.0)
	_ = l_MAX
	var l_r int64 = jd2f(jd((jf((jd2f(jl2d(jgetf_red(l_basicColor))))) / jf(l_MAX))))
	_ = l_r
	var l_g int64 = jd2f(jd((jf((jd2f(jl2d(jgetf_green(l_basicColor))))) / jf(l_MAX))))
	_ = l_g
	var l_b int64 = jd2f(jd((jf((jd2f(jl2d(jgetf_blue(l_basicColor))))) / jf(l_MAX))))
	_ = l_b
	var l_width int64 = jm_getWidth_0(l_image)
	_ = l_width
	if (jexc != 0) {
		return 0
	}
	var l_height int64 = jm_getHeight_0(l_image)
	_ = l_height
	if (jexc != 0) {
		return 0
	}
	var l_colorModel int64 = 0
	_ = l_colorModel
	var l_dataElements int64 = 0
	_ = l_dataElements
	var l_ax int64 = 0
	_ = l_ax
	var l_rx int64 = 0
	_ = l_rx
	var l_gx int64 = 0
	_ = l_gx
	var l_bx int64 = 0
	_ = l_bx
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N73576 bool = true
		_ = jfirst_N73576
		for {
			if (!jfirst_N73576) {
				l_index = ji((l_index + 1))
			}
			jfirst_N73576 = false
			if (!jt(jb((l_index < l_width)))) {
				break
			}
			{
				var l_index2 int64 = 0
				_ = l_index2
				var jfirst_N73584 bool = true
				_ = jfirst_N73584
				for {
					if (!jfirst_N73584) {
						l_index2 = ji((l_index2 + 1))
					}
					jfirst_N73584 = false
					if (!jt(jb((l_index2 < l_height)))) {
						break
					}
					l_colorModel = jm_getColorModel_0(l_newBufferedImage)
					if (jexc != 0) {
						break
					}
					l_dataElements = jm_getDataElements_3__hIIN(jm_getRaster_0(l_newBufferedImage), l_index, l_index2, 0)
					if (jexc != 0) {
						break
					}
					l_ax = jm_getAlpha_1__hO(l_colorModel, l_dataElements)
					if (jexc != 0) {
						break
					}
					l_rx = jm_getRed_1__hO(l_colorModel, l_dataElements)
					if (jexc != 0) {
						break
					}
					l_gx = jm_getGreen_1__hO(l_colorModel, l_dataElements)
					if (jexc != 0) {
						break
					}
					l_bx = jm_getBlue_1__hO(l_colorModel, l_dataElements)
					if (jexc != 0) {
						break
					}
					l_rx = jr_d2i(jd2f(jd((jf(l_rx) * jf(l_r)))))
					l_gx = jr_d2i(jd2f(jd((jf(l_gx) * jf(l_g)))))
					l_bx = jr_d2i(jd2f(jd((jf(l_bx) * jf(l_b)))))
					jm_setRGB_3__hIII(l_newBufferedImage, l_index, l_index2, (((((((jishl(l_ax, 24)) | (jishl(l_rx, 16)))) | (jishl(l_gx, 8)))) | (l_bx))))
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
	return 0
	return 0
}
func ImageModifierUtil__m_setAlpha_4__pOOII(this int64, p_unusedOriginalImage int64, p_image int64, p_imageIndex int64, p_alphaInt int64) int64 {
	var l_unusedOriginalImage int64 = p_unusedOriginalImage
	_ = l_unusedOriginalImage
	var l_image int64 = p_image
	_ = l_image
	var l_imageIndex int64 = p_imageIndex
	_ = l_imageIndex
	var l_alphaInt int64 = p_alphaInt
	_ = l_alphaInt
	var l_alpha int64 = jr_i8(l_alphaInt)
	_ = l_alpha
	var l_newBufferedImage int64 = jm_getBufferedImage_1__hO(ImageModifierUtil__uget_imageUtil(this), l_image)
	_ = l_newBufferedImage
	if (jexc != 0) {
		return 0
	}
	var l_width int64 = jm_getWidth_0(l_image)
	_ = l_width
	if (jexc != 0) {
		return 0
	}
	var l_height int64 = jm_getHeight_0(l_image)
	_ = l_height
	if (jexc != 0) {
		return 0
	}
	var l_raster int64 = jm_getAlphaRaster_0(l_newBufferedImage)
	_ = l_raster
	if (jexc != 0) {
		return 0
	}
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N74573 bool = true
		_ = jfirst_N74573
		for {
			if (!jfirst_N74573) {
				l_index = ji((l_index + 1))
			}
			jfirst_N74573 = false
			if (!jt(jb((l_index < l_width)))) {
				break
			}
			{
				var l_index2 int64 = 0
				_ = l_index2
				var jfirst_N74581 bool = true
				_ = jfirst_N74581
				for {
					if (!jfirst_N74581) {
						l_index2 = ji((l_index2 + 1))
					}
					jfirst_N74581 = false
					if (!jt(jb((l_index2 < l_height)))) {
						break
					}
					jm_getPixel_3__hIIA(l_raster, l_index, l_index2, ImageModifierUtil__uget_colorArray(this))
					if (jexc != 0) {
						break
					}
					jr_aset(ImageModifierUtil__uget_colorArray(this), 0, ((l_alpha & jr_aget(ImageModifierUtil__uget_colorArray(this), 0))))
					if (jexc != 0) {
						break
					}
					jm_setPixel_3__hIIA(l_raster, l_index, l_index2, ImageModifierUtil__uget_colorArray(this))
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
	return 0
	return 0
}
func ImageModifierUtil__m_getImageArray_1__pA(this int64, p_originalImageArray int64) int64 {
	var l_originalImageArray int64 = p_originalImageArray
	_ = l_originalImageArray
	for {
		var l_newImageArray int64 = jr_newArray(jr_alen(l_originalImageArray))
		_ = l_newImageArray
		if (jexc != 0) {
			break
		}
		var l_size int64 = jr_alen(l_newImageArray)
		_ = l_size
		var l_originalImage int64 = 0
		_ = l_originalImage
		{
			var l_index int64 = 0
			_ = l_index
			var jfirst_N75156 bool = true
			_ = jfirst_N75156
			for {
				if (!jfirst_N75156) {
					l_index = ji((l_index + 1))
				}
				jfirst_N75156 = false
				if (!jt(jb((l_index < l_size)))) {
					break
				}
				l_originalImage = jr_aget(l_originalImageArray, l_index)
				if (jexc != 0) {
					break
				}
				var l_image int64 = jm_createImageWH_2__hII(ImageCreationUtil__s_getInstance_0(), jm_getWidth_0(l_originalImage), jm_getHeight_0(l_originalImage))
				_ = l_image
				if (jexc != 0) {
					break
				}
				jm_drawImage_4__hOIII(jm_getGraphics_0(l_image), l_originalImage, 0, 0, Anchor__sget_TOP_LEFT())
				if (jexc != 0) {
					break
				}
				jr_aset(l_newImageArray, l_index, l_image)
				if (jexc != 0) {
					break
				}
			}
		}
		if (jexc != 0) {
			break
		}
		return l_newImageArray
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		var l_commonStrings int64 = CommonStrings__s_getInstance_0()
		_ = l_commonStrings
		if (jexc != 0) {
			return 0
		}
		PreLogUtil__s_putOE_4__hSOSU(jgetf_EXCEPTION(l_commonStrings), this, jr_literal(&jls_fb66a319e6f7, "getImageArray"), l_e)
		if (jexc != 0) {
			return 0
		}
		return l_originalImageArray
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func ImageModifierUtil__m_handleImage_3__pAIO(this int64, p_imageArray int64, p_index int64, p_image int64) int64 {
	var l_imageArray int64 = p_imageArray
	_ = l_imageArray
	var l_index int64 = p_index
	_ = l_index
	var l_image int64 = p_image
	_ = l_image
	return 0
	return 0
}
func ImageModifierUtil__m_reset_0(this int64) int64 {
	return 0
	return 0
}
var jls_fb66a319e6f7 int64 = 0

