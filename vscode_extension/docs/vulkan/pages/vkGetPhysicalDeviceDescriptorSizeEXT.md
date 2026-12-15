[**vkGetPhysicalDeviceDescriptorSizeEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceDescriptorSizeEXT.html) — Report specific descriptor sizes for each descriptor type

To query the size of a heap descriptor for a specific [VkDescriptorType](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html), call:

```c
// Provided by VK_EXT_descriptor_heap
VkDeviceSize vkGetPhysicalDeviceDescriptorSizeEXT(
    VkPhysicalDevice physicalDevice,
    VkDescriptorType descriptorType);
```

## Parameters

- `physicalDevice` is the physical device from which to query the descriptor sizes.
- `descriptorType` is a [VkDescriptorType](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html) specifying the type of heap descriptor to query the size for.

## Description

The return value of this function will be a [VkDeviceSize](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceSize.html) indicating the size in bytes (N) of a heap descriptor with a type equal to `descriptorType`. When a descriptor of this type is written by [vkWriteResourceDescriptorsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkWriteResourceDescriptorsEXT.html) or [vkWriteSamplerDescriptorsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkWriteSamplerDescriptorsEXT.html), only the first N bytes are written; the rest will not be accessed and **can** be safely discarded when copying descriptors around. Additionally, those first N bytes are the only bytes that will be accessed when the descriptor is accessed in the shader. N will never be larger than the applicable limits in [VkPhysicalDeviceDescriptorHeapTensorPropertiesARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceDescriptorHeapTensorPropertiesARM.html) or [VkPhysicalDeviceDescriptorHeapPropertiesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceDescriptorHeapPropertiesEXT.html).

> Values returned by this function may be non power-of-two.

> This command is not intended for general use, and is for tools that already take advantage of tighter packing with other similar features (e.g. `VK_EXT_descriptor_buffer`) to optimize accesses in some cases. Applications can safely ignore this function and are advised to do so, to avoid depending on non-portable packing.

### Valid Usage

- `descriptorType` **must** be one of [VK\_DESCRIPTOR\_TYPE\_SAMPLER](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html), [VK\_DESCRIPTOR\_TYPE\_UNIFORM\_BUFFER](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html), [VK\_DESCRIPTOR\_TYPE\_STORAGE\_BUFFER](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html), [VK\_DESCRIPTOR\_TYPE\_SAMPLED\_IMAGE](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html), [VK\_DESCRIPTOR\_TYPE\_STORAGE\_IMAGE](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html), [VK\_DESCRIPTOR\_TYPE\_UNIFORM\_TEXEL\_BUFFER](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html), [VK\_DESCRIPTOR\_TYPE\_STORAGE\_TEXEL\_BUFFER](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html), [VK\_DESCRIPTOR\_TYPE\_SAMPLE\_WEIGHT\_IMAGE\_QCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html), [VK\_DESCRIPTOR\_TYPE\_BLOCK\_MATCH\_IMAGE\_QCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html), [VK\_DESCRIPTOR\_TYPE\_ACCELERATION\_STRUCTURE\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html), [VK\_DESCRIPTOR\_TYPE\_ACCELERATION\_STRUCTURE\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html), [VK\_DESCRIPTOR\_TYPE\_PARTITIONED\_ACCELERATION\_STRUCTURE\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html), [VK\_DESCRIPTOR\_TYPE\_TENSOR\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html), or [VK\_DESCRIPTOR\_TYPE\_INPUT\_ATTACHMENT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html)

## See Also

[VK\_EXT\_descriptor\_heap](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_descriptor_heap.html), [VkDescriptorType](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html), [VkPhysicalDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDevice.html)
