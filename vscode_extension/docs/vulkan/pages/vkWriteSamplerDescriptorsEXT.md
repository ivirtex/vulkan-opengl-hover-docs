[**vkWriteSamplerDescriptorsEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/vkWriteSamplerDescriptorsEXT.html) — Write sampler descriptors to memory

To write sampler descriptors to memory, call:

```c
// Provided by VK_EXT_descriptor_heap
VkResult vkWriteSamplerDescriptorsEXT(
    VkDevice device,
    uint32_t samplerCount,
    const VkSamplerCreateInfo* pSamplers,
    const VkHostAddressRangeEXT* pDescriptors);
```

## Parameters

- `device` is the logical device that the descriptors are for.
- `samplerCount` is the number of elements in `pSamplers` and `pDescriptors`.
- `pSamplers` is a pointer to an array of [VkSamplerCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerCreateInfo.html) structures defining properties of the sampler descriptors that will be written.
- `pDescriptors` is a pointer to an array of [VkHostAddressRangeEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkHostAddressRangeEXT.html) structures defining the host address ranges that will be written to for each descriptor.

## Description

Each descriptor will be written to `pDescriptors`\[i].`address` where i is the index of its create info in `pSamplers`.

Descriptors written using a fully identical [VkSamplerCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerCreateInfo.html) structure on the same [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html) will always return the same bit pattern. If the [descriptorHeapCaptureReplay](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-descriptorHeapCaptureReplay) feature is enabled, descriptors written using a fully identical [VkSamplerCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerCreateInfo.html) structure on a [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html) created from the same [VkPhysicalDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDevice.html) with identical parameters will always return the same bit pattern.

> YCBCR samplers must be embedded in a shader by using [VkShaderDescriptorSetAndBindingMappingInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderDescriptorSetAndBindingMappingInfoEXT.html), they cannot be specified here.

### Valid Usage

- The [`descriptorHeap`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-descriptorHeap) feature **must** be enabled
- The `size` member of each element of `pDescriptors` **must** be greater than or equal to the value returned by [vkGetPhysicalDeviceDescriptorSizeEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceDescriptorSizeEXT.html) with a `descriptorType` equal to [VK\_DESCRIPTOR\_TYPE\_SAMPLER](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html)
- Elements of `pSamplers` **must** not include [VkSamplerYcbcrConversionInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerYcbcrConversionInfo.html) structures in their `pNext` chains
- If the `borderColor` of any element of `pSamplers` is [VK\_BORDER\_COLOR\_FLOAT\_CUSTOM\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBorderColor.html) or [VK\_BORDER\_COLOR\_INT\_CUSTOM\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBorderColor.html), [VkSamplerCustomBorderColorIndexCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerCustomBorderColorIndexCreateInfoEXT.html) **must** be included in the `pNext` chain of that element
- If the `borderColor` of any element of `pSamplers` is [VK\_BORDER\_COLOR\_FLOAT\_CUSTOM\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBorderColor.html) or [VK\_BORDER\_COLOR\_INT\_CUSTOM\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBorderColor.html), [VkSamplerCustomBorderColorIndexCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerCustomBorderColorIndexCreateInfoEXT.html)::`index` **must** be a value less than [`maxCustomBorderColorSamplers`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#limits-maxCustomBorderColorSamplers)
- If there is a [VkDebugUtilsObjectNameInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDebugUtilsObjectNameInfoEXT.html) structure in the `pNext` chain of any element of `pSamplers`, its `objectType` **must** be [VK\_OBJECT\_TYPE\_UNKNOWN](https://docs.vulkan.org/refpages/latest/refpages/source/VkObjectType.html)
- Each element of `pDescriptors` **must** specify a unique, non-overlapping address range

### Return Codes

On success, this command returns

`VK_SUCCESS`

On failure, this command returns

`VK_ERROR_OUT_OF_DEVICE_MEMORY`, `VK_ERROR_OUT_OF_HOST_MEMORY`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_EXT\_descriptor\_heap](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_descriptor_heap.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkHostAddressRangeEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkHostAddressRangeEXT.html), [VkSamplerCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerCreateInfo.html)
