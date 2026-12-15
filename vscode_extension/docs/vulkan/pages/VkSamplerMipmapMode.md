[**VkSamplerMipmapMode**](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerMipmapMode.html) — Specify mipmap mode used for texture lookups

Possible values of the [VkSamplerCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerCreateInfo.html)::`mipmapMode`, specifying the mipmap mode used for texture lookups, are:

```c
// Provided by VK_VERSION_1_0
typedef enum VkSamplerMipmapMode {
    VK_SAMPLER_MIPMAP_MODE_NEAREST = 0,
    VK_SAMPLER_MIPMAP_MODE_LINEAR = 1,
} VkSamplerMipmapMode;
```

## Description

- [VK\_SAMPLER\_MIPMAP\_MODE\_NEAREST](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerMipmapMode.html) specifies nearest filtering.
- [VK\_SAMPLER\_MIPMAP\_MODE\_LINEAR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerMipmapMode.html) specifies linear filtering.

These modes are described in detail in [Texel Filtering](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#textures-texel-filtering).

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkSamplerCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerCreateInfo.html)
