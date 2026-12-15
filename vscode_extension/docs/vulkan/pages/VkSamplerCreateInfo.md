[**VkSamplerCreateInfo**](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerCreateInfo.html) — Structure specifying parameters of a newly created sampler

The `VkSamplerCreateInfo` structure is defined as:

```c
// Provided by VK_VERSION_1_0
typedef struct VkSamplerCreateInfo {
    VkStructureType sType;
    const void* pNext;
    VkSamplerCreateFlags flags;
    VkFilter magFilter;
    VkFilter minFilter;
    VkSamplerMipmapMode mipmapMode;
    VkSamplerAddressMode addressModeU;
    VkSamplerAddressMode addressModeV;
    VkSamplerAddressMode addressModeW;
    float mipLodBias;
    VkBool32 anisotropyEnable;
    float maxAnisotropy;
    VkBool32 compareEnable;
    VkCompareOp compareOp;
    float minLod;
    float maxLod;
    VkBorderColor borderColor;
    VkBool32 unnormalizedCoordinates;
} VkSamplerCreateInfo;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `flags` is a bitmask of [VkSamplerCreateFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerCreateFlagBits.html) describing additional parameters of the sampler.
- `magFilter` is a [VkFilter](https://docs.vulkan.org/refpages/latest/refpages/source/VkFilter.html) value specifying the magnification filter to apply to lookups.
- `minFilter` is a [VkFilter](https://docs.vulkan.org/refpages/latest/refpages/source/VkFilter.html) value specifying the minification filter to apply to lookups.
- `mipmapMode` is a [VkSamplerMipmapMode](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerMipmapMode.html) value specifying the mipmap filter to apply to lookups.
- `addressModeU` is a [VkSamplerAddressMode](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerAddressMode.html) value specifying the [wrapping operation](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#textures-wrapping-operation) used when the i coordinate used to sample the image would be out of bounds.
- `addressModeV` is a [VkSamplerAddressMode](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerAddressMode.html) value specifying the [wrapping operation](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#textures-wrapping-operation) used when the j coordinate used to sample the image would be out of bounds.
- `addressModeW` is a [VkSamplerAddressMode](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerAddressMode.html) value specifying the [wrapping operation](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#textures-wrapping-operation) used when the k coordinate used to sample the image would be out of bounds. If `unnormalizedCoordinates` is [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html), `addressModeW` is ignored.
- `mipLodBias` is the bias to be added to mipmap LOD calculation and bias provided by image sampling functions in SPIR-V, as described in the [LOD Operation](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#textures-level-of-detail-operation) section.
- `anisotropyEnable` is [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html) to enable anisotropic filtering, as described in the [Texel Anisotropic Filtering](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#textures-texel-anisotropic-filtering) section, or [VK\_FALSE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_FALSE.html) otherwise.
- `maxAnisotropy` is the anisotropy value clamp used by the sampler when `anisotropyEnable` is [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html). If `anisotropyEnable` is [VK\_FALSE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_FALSE.html), `maxAnisotropy` is ignored.
- `compareEnable` is [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html) to enable comparison against a reference value during lookups, or [VK\_FALSE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_FALSE.html) otherwise.

  - Note: Some implementations will default to shader state if this member does not match.
- `compareOp` is a [VkCompareOp](https://docs.vulkan.org/refpages/latest/refpages/source/VkCompareOp.html) value specifying the comparison operator to apply to fetched data before filtering as described in the [Depth Compare Operation](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#textures-depth-compare-operation) section.
- `minLod` is used to clamp the [minimum of the computed LOD value](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#textures-level-of-detail-operation).
- `maxLod` is used to clamp the [maximum of the computed LOD value](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#textures-level-of-detail-operation). To avoid clamping the maximum value, set `maxLod` to the constant [VK\_LOD\_CLAMP\_NONE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_LOD_CLAMP_NONE.html).
- `borderColor` is a [VkBorderColor](https://docs.vulkan.org/refpages/latest/refpages/source/VkBorderColor.html) value specifying the predefined border color to use.
- `unnormalizedCoordinates` controls whether to use unnormalized or normalized texel coordinates to address texels of the image. When `unnormalizedCoordinates` is [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html), the range of the image coordinates used to lookup the texel is in the range of zero to the image size in each dimension. When `unnormalizedCoordinates` is [VK\_FALSE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_FALSE.html), the range of image coordinates is zero to one.

  When `unnormalizedCoordinates` is [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html), images the sampler is used with in the shader have the following requirements:

  - The `viewType` **must** be either [VK\_IMAGE\_VIEW\_TYPE\_1D](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageViewType.html) or [VK\_IMAGE\_VIEW\_TYPE\_2D](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageViewType.html).
  - The image view **must** have a single layer and a single mip level.

    When `unnormalizedCoordinates` is [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html), image built-in functions in the shader that use the sampler have the following requirements:
  - The functions **must** not use projection.
  - The functions **must** not use offsets.

## Description

> Mapping of OpenGL to Vulkan Filter Modes
>
> `magFilter` values of [VK\_FILTER\_NEAREST](https://docs.vulkan.org/refpages/latest/refpages/source/VkFilter.html) and [VK\_FILTER\_LINEAR](https://docs.vulkan.org/refpages/latest/refpages/source/VkFilter.html) directly correspond to `GL_NEAREST` and `GL_LINEAR` magnification filters. `minFilter` and `mipmapMode` combine to correspond to the similarly named OpenGL minification filter of `GL_minFilter_MIPMAP_mipmapMode` (e.g. `minFilter` of [VK\_FILTER\_LINEAR](https://docs.vulkan.org/refpages/latest/refpages/source/VkFilter.html) and `mipmapMode` of [VK\_SAMPLER\_MIPMAP\_MODE\_NEAREST](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerMipmapMode.html) correspond to `GL_LINEAR_MIPMAP_NEAREST`).
>
> There are no Vulkan filter modes that directly correspond to OpenGL minification filters of `GL_LINEAR` or `GL_NEAREST`, but they **can** be emulated using [VK\_SAMPLER\_MIPMAP\_MODE\_NEAREST](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerMipmapMode.html), `minLod` = 0, and `maxLod` = 0.25, and using `minFilter` = [VK\_FILTER\_LINEAR](https://docs.vulkan.org/refpages/latest/refpages/source/VkFilter.html) or `minFilter` = [VK\_FILTER\_NEAREST](https://docs.vulkan.org/refpages/latest/refpages/source/VkFilter.html), respectively.
>
> Note that using a `maxLod` of zero would cause [magnification](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#textures-texel-filtering) to always be performed, and the `magFilter` to always be used. This is valid, just not an exact match for OpenGL behavior. Clamping the maximum LOD to 0.25 allows the λ value to be non-zero and minification to be performed, while still always rounding down to the base level. If the `minFilter` and `magFilter` are equal, then using a `maxLod` of zero also works.

The maximum number of sampler objects which **can** be simultaneously created on a device is implementation-dependent and specified by the [`maxSamplerAllocationCount`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#limits-maxSamplerAllocationCount) member of the [VkPhysicalDeviceLimits](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceLimits.html) structure.

> For historical reasons, if `maxSamplerAllocationCount` is exceeded, some implementations may return [VK\_ERROR\_TOO\_MANY\_OBJECTS](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html). Exceeding this limit will result in undefined behavior, and an application should not rely on the use of the returned error code in order to identify when the limit is reached.

Since [VkSampler](https://docs.vulkan.org/refpages/latest/refpages/source/VkSampler.html) is a non-dispatchable handle type, implementations **may** return the same handle for sampler state vectors that are identical. In such cases, all such objects would only count once against the `maxSamplerAllocationCount` limit.

When this structure is used to write a descriptor via [vkWriteSamplerDescriptorsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkWriteSamplerDescriptorsEXT.html), applications **can** give the descriptor a debug name in a similar way to naming an object, via the [VkDebugUtilsObjectNameInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDebugUtilsObjectNameInfoEXT.html) structure. However, as there is no actual object, [VkDebugUtilsObjectNameInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDebugUtilsObjectNameInfoEXT.html) **must** be passed via the `pNext` chain of this structure, with a `objectType` of [VK\_OBJECT\_TYPE\_UNKNOWN](https://docs.vulkan.org/refpages/latest/refpages/source/VkObjectType.html) and a `objectHandle` of [VK\_NULL\_HANDLE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NULL_HANDLE.html). The name is attached to the unique set of descriptor bits written by the implementation, and writing the same bits again with new debug info **may** rename the original descriptor.

> Implementations are not prevented from returning the same bits for different descriptors. This can result in multiple different samplers mapping to the same name.

[VkDebugUtilsObjectNameInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDebugUtilsObjectNameInfoEXT.html) **can** also be chained in the same way when defining an embedded sampler via [VkDescriptorSetAndBindingMappingEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorSetAndBindingMappingEXT.html), naming the embedded sampler.

[View all valid usage rules](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerCreateInfo.html#_description)
