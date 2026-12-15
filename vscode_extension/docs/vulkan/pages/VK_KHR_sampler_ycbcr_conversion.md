[**VK_KHR_sampler_ycbcr_conversion**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_sampler_ycbcr_conversion.html) — device extension

## Description

The use of Y′CBCR sampler conversion is an area in 3D graphics not used by most Vulkan developers. It is mainly used for processing inputs from video decoders and cameras. The use of the extension assumes basic knowledge of Y′CBCR concepts.

This extension provides the ability to perform specified color space conversions during texture sampling operations for the Y′CBCR color space natively. It also adds a selection of multi-planar formats, image aspect plane, and the ability to bind memory to the planes of an image collectively or separately.

## Promotion to Vulkan 1.1

All functionality in this extension is included in core Vulkan 1.1, with the KHR suffix omitted. However, if Vulkan 1.1 is supported and this extension is not, the `samplerYcbcrConversion` capability is optional. The original type, enum, and command names are still available as aliases of the core functionality.

## Promotion to Vulkan 1.4

If Vulkan 1.4 is supported, support for the `samplerYcbcrConversion` capability is required.

## New Object Types

- [VkSamplerYcbcrConversionKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerYcbcrConversionKHR.html)

## New Commands

- [vkCreateSamplerYcbcrConversionKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateSamplerYcbcrConversionKHR.html)
- [vkDestroySamplerYcbcrConversionKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkDestroySamplerYcbcrConversionKHR.html)

## New Structures

- [VkSamplerYcbcrConversionCreateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerYcbcrConversionCreateInfoKHR.html)
- Extending [VkBindImageMemoryInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkBindImageMemoryInfo.html):

  - [VkBindImagePlaneMemoryInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkBindImagePlaneMemoryInfoKHR.html)
- Extending [VkImageFormatProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageFormatProperties2.html):

  - [VkSamplerYcbcrConversionImageFormatPropertiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerYcbcrConversionImageFormatPropertiesKHR.html)
- Extending [VkImageMemoryRequirementsInfo2](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageMemoryRequirementsInfo2.html):

  - [VkImagePlaneMemoryRequirementsInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImagePlaneMemoryRequirementsInfoKHR.html)
- Extending [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html), [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html):

  - [VkPhysicalDeviceSamplerYcbcrConversionFeaturesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceSamplerYcbcrConversionFeaturesKHR.html)
- Extending [VkSamplerCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerCreateInfo.html), [VkImageViewCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageViewCreateInfo.html):

  - [VkSamplerYcbcrConversionInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerYcbcrConversionInfoKHR.html)

## New Enums

- [VkChromaLocationKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkChromaLocationKHR.html)
- [VkSamplerYcbcrModelConversionKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerYcbcrModelConversionKHR.html)
- [VkSamplerYcbcrRangeKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerYcbcrRangeKHR.html)

## New Enum Constants

- `VK_KHR_SAMPLER_YCBCR_CONVERSION_EXTENSION_NAME`
- `VK_KHR_SAMPLER_YCBCR_CONVERSION_SPEC_VERSION`
- Extending [VkChromaLocation](https://docs.vulkan.org/refpages/latest/refpages/source/VkChromaLocation.html):

  - [VK\_CHROMA\_LOCATION\_COSITED\_EVEN\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkChromaLocationKHR.html)
  - [VK\_CHROMA\_LOCATION\_MIDPOINT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkChromaLocationKHR.html)
- Extending [VkFormat](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html):

  - [VK\_FORMAT\_B10X6G10X6R10X6G10X6\_422\_UNORM\_4PACK16\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_B12X4G12X4R12X4G12X4\_422\_UNORM\_4PACK16\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_B16G16R16G16\_422\_UNORM\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_B8G8R8G8\_422\_UNORM\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_G10X6B10X6G10X6R10X6\_422\_UNORM\_4PACK16\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_G10X6\_B10X6R10X6\_2PLANE\_420\_UNORM\_3PACK16\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_G10X6\_B10X6R10X6\_2PLANE\_422\_UNORM\_3PACK16\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_G10X6\_B10X6\_R10X6\_3PLANE\_420\_UNORM\_3PACK16\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_G10X6\_B10X6\_R10X6\_3PLANE\_422\_UNORM\_3PACK16\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_G10X6\_B10X6\_R10X6\_3PLANE\_444\_UNORM\_3PACK16\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_G12X4B12X4G12X4R12X4\_422\_UNORM\_4PACK16\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_G12X4\_B12X4R12X4\_2PLANE\_420\_UNORM\_3PACK16\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_G12X4\_B12X4R12X4\_2PLANE\_422\_UNORM\_3PACK16\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_G12X4\_B12X4\_R12X4\_3PLANE\_420\_UNORM\_3PACK16\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_G12X4\_B12X4\_R12X4\_3PLANE\_422\_UNORM\_3PACK16\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_G12X4\_B12X4\_R12X4\_3PLANE\_444\_UNORM\_3PACK16\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_G16B16G16R16\_422\_UNORM\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_G16\_B16R16\_2PLANE\_420\_UNORM\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_G16\_B16R16\_2PLANE\_422\_UNORM\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_G16\_B16\_R16\_3PLANE\_420\_UNORM\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_G16\_B16\_R16\_3PLANE\_422\_UNORM\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_G16\_B16\_R16\_3PLANE\_444\_UNORM\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_G8B8G8R8\_422\_UNORM\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_G8\_B8R8\_2PLANE\_420\_UNORM\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_G8\_B8R8\_2PLANE\_422\_UNORM\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_G8\_B8\_R8\_3PLANE\_420\_UNORM\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_G8\_B8\_R8\_3PLANE\_422\_UNORM\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_G8\_B8\_R8\_3PLANE\_444\_UNORM\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_R10X6G10X6B10X6A10X6\_UNORM\_4PACK16\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_R10X6G10X6\_UNORM\_2PACK16\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_R10X6\_UNORM\_PACK16\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_R12X4G12X4B12X4A12X4\_UNORM\_4PACK16\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_R12X4G12X4\_UNORM\_2PACK16\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_R12X4\_UNORM\_PACK16\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
- Extending [VkFormatFeatureFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits.html):

  - [VK\_FORMAT\_FEATURE\_COSITED\_CHROMA\_SAMPLES\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits.html)
  - [VK\_FORMAT\_FEATURE\_DISJOINT\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits.html)
  - [VK\_FORMAT\_FEATURE\_MIDPOINT\_CHROMA\_SAMPLES\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits.html)
  - [VK\_FORMAT\_FEATURE\_SAMPLED\_IMAGE\_YCBCR\_CONVERSION\_CHROMA\_RECONSTRUCTION\_EXPLICIT\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits.html)
  - [VK\_FORMAT\_FEATURE\_SAMPLED\_IMAGE\_YCBCR\_CONVERSION\_CHROMA\_RECONSTRUCTION\_EXPLICIT\_FORCEABLE\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits.html)
  - [VK\_FORMAT\_FEATURE\_SAMPLED\_IMAGE\_YCBCR\_CONVERSION\_LINEAR\_FILTER\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits.html)
  - [VK\_FORMAT\_FEATURE\_SAMPLED\_IMAGE\_YCBCR\_CONVERSION\_SEPARATE\_RECONSTRUCTION\_FILTER\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits.html)
- Extending [VkImageAspectFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageAspectFlagBits.html):

  - [VK\_IMAGE\_ASPECT\_PLANE\_0\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageAspectFlagBits.html)
  - [VK\_IMAGE\_ASPECT\_PLANE\_1\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageAspectFlagBits.html)
  - [VK\_IMAGE\_ASPECT\_PLANE\_2\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageAspectFlagBits.html)
- Extending [VkImageCreateFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateFlagBits.html):

  - [VK\_IMAGE\_CREATE\_DISJOINT\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateFlagBits.html)
- Extending [VkObjectType](https://docs.vulkan.org/refpages/latest/refpages/source/VkObjectType.html):

  - [VK\_OBJECT\_TYPE\_SAMPLER\_YCBCR\_CONVERSION\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkObjectType.html)
- Extending [VkSamplerYcbcrModelConversion](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerYcbcrModelConversion.html):

  - [VK\_SAMPLER\_YCBCR\_MODEL\_CONVERSION\_RGB\_IDENTITY\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerYcbcrModelConversionKHR.html)
  - [VK\_SAMPLER\_YCBCR\_MODEL\_CONVERSION\_YCBCR\_2020\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerYcbcrModelConversionKHR.html)
  - [VK\_SAMPLER\_YCBCR\_MODEL\_CONVERSION\_YCBCR\_601\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerYcbcrModelConversionKHR.html)
  - [VK\_SAMPLER\_YCBCR\_MODEL\_CONVERSION\_YCBCR\_709\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerYcbcrModelConversionKHR.html)
  - [VK\_SAMPLER\_YCBCR\_MODEL\_CONVERSION\_YCBCR\_IDENTITY\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerYcbcrModelConversionKHR.html)
- Extending [VkSamplerYcbcrRange](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerYcbcrRange.html):

  - [VK\_SAMPLER\_YCBCR\_RANGE\_ITU\_FULL\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerYcbcrRangeKHR.html)
  - [VK\_SAMPLER\_YCBCR\_RANGE\_ITU\_NARROW\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerYcbcrRangeKHR.html)
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_BIND\_IMAGE\_PLANE\_MEMORY\_INFO\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_IMAGE\_PLANE\_MEMORY\_REQUIREMENTS\_INFO\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_SAMPLER\_YCBCR\_CONVERSION\_FEATURES\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_SAMPLER\_YCBCR\_CONVERSION\_CREATE\_INFO\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_SAMPLER\_YCBCR\_CONVERSION\_IMAGE\_FORMAT\_PROPERTIES\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_SAMPLER\_YCBCR\_CONVERSION\_INFO\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)

If [VK\_EXT\_debug\_report](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_debug_report.html) is supported:

- Extending [VkDebugReportObjectTypeEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDebugReportObjectTypeEXT.html):

  - [VK\_DEBUG\_REPORT\_OBJECT\_TYPE\_SAMPLER\_YCBCR\_CONVERSION\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDebugReportObjectTypeEXT.html)
  - [VK\_DEBUG\_REPORT\_OBJECT\_TYPE\_SAMPLER\_YCBCR\_CONVERSION\_KHR\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDebugReportObjectTypeEXT.html)
