[**VkImageSubresourceLayers**](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageSubresourceLayers.html) — Structure specifying an image subresource layers

The `VkImageSubresourceLayers` structure is defined as:

```c
// Provided by VK_VERSION_1_0
typedef struct VkImageSubresourceLayers {
    VkImageAspectFlags aspectMask;
    uint32_t mipLevel;
    uint32_t baseArrayLayer;
    uint32_t layerCount;
} VkImageSubresourceLayers;
```

## Members

- `aspectMask` is a combination of [VkImageAspectFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageAspectFlagBits.html), selecting the color, depth and/or stencil aspects to be copied.
- `mipLevel` is the mipmap level to copy.
- `baseArrayLayer` and `layerCount` are the starting layer and number of layers to copy.

## Description

The *layer count* of a `VkImageSubresourceLayers` is `layerCount`. If `layerCount` is [VK\_REMAINING\_ARRAY\_LAYERS](https://docs.vulkan.org/refpages/latest/refpages/source/VK_REMAINING_ARRAY_LAYERS.html), the layer count is the `arrayLayers` member of the [VkImageCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateInfo.html) used to create the image minus `baseArrayLayer`.

### Valid Usage

- If `aspectMask` contains [VK\_IMAGE\_ASPECT\_COLOR\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageAspectFlagBits.html), it **must** not contain either of [VK\_IMAGE\_ASPECT\_DEPTH\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageAspectFlagBits.html) or [VK\_IMAGE\_ASPECT\_STENCIL\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageAspectFlagBits.html)
- `aspectMask` **must** not contain [VK\_IMAGE\_ASPECT\_METADATA\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageAspectFlagBits.html)
- `aspectMask` **must** not include `VK_IMAGE_ASPECT_MEMORY_PLANE_i_BIT_EXT` for any index *i*
- If the [`maintenance5`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-maintenance5) feature is not enabled, `layerCount` **must** not be [VK\_REMAINING\_ARRAY\_LAYERS](https://docs.vulkan.org/refpages/latest/refpages/source/VK_REMAINING_ARRAY_LAYERS.html)
- If `layerCount` is not [VK\_REMAINING\_ARRAY\_LAYERS](https://docs.vulkan.org/refpages/latest/refpages/source/VK_REMAINING_ARRAY_LAYERS.html), it **must** be greater than 0
