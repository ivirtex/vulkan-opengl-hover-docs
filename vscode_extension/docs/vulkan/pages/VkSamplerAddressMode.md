[**VkSamplerAddressMode**](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerAddressMode.html) — Specify behavior of sampling with texture coordinates outside an image

Possible values of the [VkSamplerCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerCreateInfo.html)::`addressMode*` parameters, corresponding to different [wrapping operations](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#textures-wrapping-operation) used during sampling, are:

```c
// Provided by VK_VERSION_1_0
typedef enum VkSamplerAddressMode {
    VK_SAMPLER_ADDRESS_MODE_REPEAT = 0,
    VK_SAMPLER_ADDRESS_MODE_MIRRORED_REPEAT = 1,
    VK_SAMPLER_ADDRESS_MODE_CLAMP_TO_EDGE = 2,
    VK_SAMPLER_ADDRESS_MODE_CLAMP_TO_BORDER = 3,
  // Provided by VK_VERSION_1_2, VK_KHR_sampler_mirror_clamp_to_edge
    VK_SAMPLER_ADDRESS_MODE_MIRROR_CLAMP_TO_EDGE = 4,
  // Provided by VK_KHR_sampler_mirror_clamp_to_edge
  // VK_SAMPLER_ADDRESS_MODE_MIRROR_CLAMP_TO_EDGE_KHR is a legacy alias
    VK_SAMPLER_ADDRESS_MODE_MIRROR_CLAMP_TO_EDGE_KHR = VK_SAMPLER_ADDRESS_MODE_MIRROR_CLAMP_TO_EDGE,
} VkSamplerAddressMode;
```

## Description

- [VK\_SAMPLER\_ADDRESS\_MODE\_REPEAT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerAddressMode.html) specifies that the repeat wrap mode will be used.
- [VK\_SAMPLER\_ADDRESS\_MODE\_MIRRORED\_REPEAT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerAddressMode.html) specifies that the mirrored repeat wrap mode will be used.
- [VK\_SAMPLER\_ADDRESS\_MODE\_CLAMP\_TO\_EDGE](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerAddressMode.html) specifies that the clamp to edge wrap mode will be used.
- [VK\_SAMPLER\_ADDRESS\_MODE\_CLAMP\_TO\_BORDER](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerAddressMode.html) specifies that the clamp to border wrap mode will be used.
- [VK\_SAMPLER\_ADDRESS\_MODE\_MIRROR\_CLAMP\_TO\_EDGE](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerAddressMode.html) specifies that the mirror clamp to edge wrap mode will be used. This is only valid if the [`samplerMirrorClampToEdge`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-samplerMirrorClampToEdge) feature is enabled, or if the `VK_KHR_sampler_mirror_clamp_to_edge` extension is enabled.

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkSamplerCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerCreateInfo.html)
