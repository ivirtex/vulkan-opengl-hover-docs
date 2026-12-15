[**VkStencilFaceFlagBits**](https://docs.vulkan.org/refpages/latest/refpages/source/VkStencilFaceFlagBits.html) — Bitmask specifying sets of stencil state for which to update the compare mask

[VkStencilFaceFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkStencilFaceFlagBits.html) values are:

```c
// Provided by VK_VERSION_1_0
typedef enum VkStencilFaceFlagBits {
    VK_STENCIL_FACE_FRONT_BIT = 0x00000001,
    VK_STENCIL_FACE_BACK_BIT = 0x00000002,
    VK_STENCIL_FACE_FRONT_AND_BACK = 0x00000003,
  // VK_STENCIL_FRONT_AND_BACK is a legacy alias
    VK_STENCIL_FRONT_AND_BACK = VK_STENCIL_FACE_FRONT_AND_BACK,
} VkStencilFaceFlagBits;
```

## Description

- [VK\_STENCIL\_FACE\_FRONT\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStencilFaceFlagBits.html) specifies that only the front set of stencil state is updated.
- [VK\_STENCIL\_FACE\_BACK\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStencilFaceFlagBits.html) specifies that only the back set of stencil state is updated.
- [VK\_STENCIL\_FACE\_FRONT\_AND\_BACK](https://docs.vulkan.org/refpages/latest/refpages/source/VkStencilFaceFlagBits.html) is the combination of [VK\_STENCIL\_FACE\_FRONT\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStencilFaceFlagBits.html) and [VK\_STENCIL\_FACE\_BACK\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStencilFaceFlagBits.html), and specifies that both sets of stencil state are updated.

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkStencilFaceFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkStencilFaceFlags.html)
