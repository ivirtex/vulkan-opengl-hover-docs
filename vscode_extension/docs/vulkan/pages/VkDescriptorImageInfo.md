[**VkDescriptorImageInfo**](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorImageInfo.html) — Structure specifying descriptor image information

The `VkDescriptorImageInfo` structure is defined as:

```c
// Provided by VK_VERSION_1_0
typedef struct VkDescriptorImageInfo {
    VkSampler sampler;
    VkImageView imageView;
    VkImageLayout imageLayout;
} VkDescriptorImageInfo;
```

## Members

- `sampler` is a sampler handle, and is used in descriptor updates for types [VK\_DESCRIPTOR\_TYPE\_SAMPLER](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html) and [VK\_DESCRIPTOR\_TYPE\_COMBINED\_IMAGE\_SAMPLER](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html) if the binding being updated does not use immutable samplers.
- `imageView` is [VK\_NULL\_HANDLE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NULL_HANDLE.html) or an image view handle, and is used in descriptor updates for types [VK\_DESCRIPTOR\_TYPE\_SAMPLED\_IMAGE](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html), [VK\_DESCRIPTOR\_TYPE\_STORAGE\_IMAGE](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html), [VK\_DESCRIPTOR\_TYPE\_COMBINED\_IMAGE\_SAMPLER](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html), and [VK\_DESCRIPTOR\_TYPE\_INPUT\_ATTACHMENT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html).
- `imageLayout` is the layout that the image subresources accessible from `imageView` will be in at the time this descriptor is accessed. `imageLayout` is used in descriptor updates for types [VK\_DESCRIPTOR\_TYPE\_SAMPLED\_IMAGE](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html), [VK\_DESCRIPTOR\_TYPE\_STORAGE\_IMAGE](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html), [VK\_DESCRIPTOR\_TYPE\_COMBINED\_IMAGE\_SAMPLER](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html), and [VK\_DESCRIPTOR\_TYPE\_INPUT\_ATTACHMENT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html).

## Description

Members of `VkDescriptorImageInfo` that are not used in an update (as described above) are ignored.

### Valid Usage

- `imageView` **must** not be a 2D array image view created from a 3D image
- If `imageView` is a 2D view created from a 3D image, then `descriptorType` **must** be [VK\_DESCRIPTOR\_TYPE\_STORAGE\_IMAGE](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html), [VK\_DESCRIPTOR\_TYPE\_SAMPLED\_IMAGE](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html), or [VK\_DESCRIPTOR\_TYPE\_COMBINED\_IMAGE\_SAMPLER](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html)
- If `imageView` is a 2D view created from a 3D image, then the image **must** have been created with [VK\_IMAGE\_CREATE\_2D\_VIEW\_COMPATIBLE\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateFlagBits.html) set
- If the [`image2DViewOf3D`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-image2DViewOf3D) feature is not enabled or `descriptorType` is not [VK\_DESCRIPTOR\_TYPE\_STORAGE\_IMAGE](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html) then `imageView` **must** not be a 2D view created from a 3D image
- If the [`sampler2DViewOf3D`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-sampler2DViewOf3D) feature is not enabled or `descriptorType` is not [VK\_DESCRIPTOR\_TYPE\_SAMPLED\_IMAGE](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html) or [VK\_DESCRIPTOR\_TYPE\_COMBINED\_IMAGE\_SAMPLER](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html) then `imageView` **must** not be a 2D view created from a 3D image
- If `imageView` is created from a depth/stencil image, the `aspectMask` used to create the `imageView` **must** include either [VK\_IMAGE\_ASPECT\_DEPTH\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageAspectFlagBits.html) or [VK\_IMAGE\_ASPECT\_STENCIL\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageAspectFlagBits.html) but not both
- If `imageLayout` is [VK\_IMAGE\_LAYOUT\_COLOR\_ATTACHMENT\_OPTIMAL](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html), then the `aspectMask` used to create `imageView` **must** not include either [VK\_IMAGE\_ASPECT\_DEPTH\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageAspectFlagBits.html) or [VK\_IMAGE\_ASPECT\_STENCIL\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageAspectFlagBits.html)
- If `imageLayout` is [VK\_IMAGE\_LAYOUT\_DEPTH\_READ\_ONLY\_STENCIL\_ATTACHMENT\_OPTIMAL](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html), [VK\_IMAGE\_LAYOUT\_DEPTH\_ATTACHMENT\_STENCIL\_READ\_ONLY\_OPTIMAL](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html), [VK\_IMAGE\_LAYOUT\_DEPTH\_READ\_ONLY\_OPTIMAL](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html), [VK\_IMAGE\_LAYOUT\_DEPTH\_ATTACHMENT\_OPTIMAL](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html), [VK\_IMAGE\_LAYOUT\_STENCIL\_READ\_ONLY\_OPTIMAL](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html), [VK\_IMAGE\_LAYOUT\_STENCIL\_ATTACHMENT\_OPTIMAL](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html), [VK\_IMAGE\_LAYOUT\_DEPTH\_STENCIL\_ATTACHMENT\_OPTIMAL](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html) or [VK\_IMAGE\_LAYOUT\_DEPTH\_STENCIL\_READ\_ONLY\_OPTIMAL](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html), then the `aspectMask` used to create `imageView` **must** not include [VK\_IMAGE\_ASPECT\_COLOR\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageAspectFlagBits.html)

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkDescriptorDataEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorDataEXT.html), [VkImageLayout](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html), [VkImageView](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageView.html), [VkSampler](https://docs.vulkan.org/refpages/latest/refpages/source/VkSampler.html), [VkWriteDescriptorSet](https://docs.vulkan.org/refpages/latest/refpages/source/VkWriteDescriptorSet.html)
