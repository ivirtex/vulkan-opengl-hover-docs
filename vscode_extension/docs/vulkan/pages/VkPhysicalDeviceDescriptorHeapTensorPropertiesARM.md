[**VkPhysicalDeviceDescriptorHeapTensorPropertiesARM**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceDescriptorHeapTensorPropertiesARM.html) — Structure describing descriptor heap tensor properties supported by an implementation

The `VkPhysicalDeviceDescriptorHeapTensorPropertiesARM` structure is defined as:

```c
// Provided by VK_EXT_descriptor_heap with VK_ARM_tensors
typedef struct VkPhysicalDeviceDescriptorHeapTensorPropertiesARM {
    VkStructureType sType;
    void* pNext;
    VkDeviceSize tensorDescriptorSize;
    VkDeviceSize tensorDescriptorAlignment;
    size_t tensorCaptureReplayOpaqueDataSize;
} VkPhysicalDeviceDescriptorHeapTensorPropertiesARM;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `tensorDescriptorSize` specifies the maximum size of tensor descriptors written by [vkWriteResourceDescriptorsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkWriteResourceDescriptorsEXT.html).
- `tensorDescriptorAlignment` specifies the required alignment of tensor descriptors within a resource heap. It must be a power-of-two value, and less than or equal to `tensorDescriptorSize`.
- `tensorCaptureReplayOpaqueDataSize` specifies the size of the opaque capture/replay data for a tensor.

## Description

If the `VkPhysicalDeviceDescriptorHeapTensorPropertiesARM` structure is included in the `pNext` chain of the [VkPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceProperties2.html) structure passed to [vkGetPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceProperties2.html), it is filled in with each corresponding implementation-dependent property.

## See Also

[VK\_ARM\_tensors](https://docs.vulkan.org/refpages/latest/refpages/source/VK_ARM_tensors.html), [VK\_EXT\_descriptor\_heap](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_descriptor_heap.html), [VkDeviceSize](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceSize.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
