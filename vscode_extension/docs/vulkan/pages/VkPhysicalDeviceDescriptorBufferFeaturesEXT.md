[**VkPhysicalDeviceDescriptorBufferFeaturesEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceDescriptorBufferFeaturesEXT.html) — Structure describing the descriptor buffer features that can be supported by an implementation

The `VkPhysicalDeviceDescriptorBufferFeaturesEXT` structure is defined as:

> This functionality is superseded by [VK\_EXT\_descriptor\_heap](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_descriptor_heap.html). See [Legacy Functionality](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#legacy-descriptor-sets) for more information.

```c
// Provided by VK_EXT_descriptor_buffer
typedef struct VkPhysicalDeviceDescriptorBufferFeaturesEXT {
    VkStructureType    sType;
    void*              pNext;
    VkBool32           descriptorBuffer;
    VkBool32           descriptorBufferCaptureReplay;
    VkBool32           descriptorBufferImageLayoutIgnored;
    VkBool32           descriptorBufferPushDescriptors;
} VkPhysicalDeviceDescriptorBufferFeaturesEXT;
```

## Members

This structure describes the following feature:

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `descriptorBuffer` indicates that the implementation supports putting shader-accessible descriptors directly in memory.
- `descriptorBufferCaptureReplay` indicates that the implementation supports capture and replay when using descriptor buffers. If this is [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html), all resources created with [VK\_BUFFER\_CREATE\_DESCRIPTOR\_BUFFER\_CAPTURE\_REPLAY\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferCreateFlagBits.html), [VK\_IMAGE\_CREATE\_DESCRIPTOR\_BUFFER\_CAPTURE\_REPLAY\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateFlagBits.html), [VK\_IMAGE\_VIEW\_CREATE\_DESCRIPTOR\_BUFFER\_CAPTURE\_REPLAY\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageViewCreateFlagBits.html), [VK\_TENSOR\_CREATE\_DESCRIPTOR\_BUFFER\_CAPTURE\_REPLAY\_BIT\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorCreateFlagBitsARM.html), [VK\_TENSOR\_VIEW\_CREATE\_DESCRIPTOR\_BUFFER\_CAPTURE\_REPLAY\_BIT\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorViewCreateFlagBitsARM.html), [VK\_SAMPLER\_CREATE\_DESCRIPTOR\_BUFFER\_CAPTURE\_REPLAY\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerCreateFlagBits.html), or [VK\_ACCELERATION\_STRUCTURE\_CREATE\_DESCRIPTOR\_BUFFER\_CAPTURE\_REPLAY\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureCreateFlagBitsKHR.html) **must** be created before resources of the same types without those flags.
- `descriptorBufferImageLayoutIgnored` indicates that the implementation will ignore `imageLayout` in `VkDescriptorImageInfo` when calling [vkGetDescriptorEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetDescriptorEXT.html).
- `descriptorBufferPushDescriptors` indicates that the implementation supports using push descriptors with descriptor buffers.

## Description

If the `VkPhysicalDeviceDescriptorBufferFeaturesEXT` structure is included in the `pNext` chain of the [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html) structure passed to [vkGetPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceFeatures2.html), it is filled in to indicate whether each corresponding feature is supported. If the application wishes to use a [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html) with any features described by `VkPhysicalDeviceDescriptorBufferFeaturesEXT`, it **must** add an instance of the structure, with the desired feature members set to [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html), to the `pNext` chain of [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html) when creating the [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html).

## See Also

[VK\_EXT\_descriptor\_buffer](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_descriptor_buffer.html), [VkBool32](https://docs.vulkan.org/refpages/latest/refpages/source/VkBool32.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
