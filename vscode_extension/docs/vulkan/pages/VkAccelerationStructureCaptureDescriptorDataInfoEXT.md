[**VkAccelerationStructureCaptureDescriptorDataInfoEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureCaptureDescriptorDataInfoEXT.html) — Structure specifying an acceleration structure for descriptor capture

Information about the acceleration structure to get descriptor buffer capture data for is passed in a `VkAccelerationStructureCaptureDescriptorDataInfoEXT` structure:

> This functionality is superseded by [VK\_EXT\_descriptor\_heap](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_descriptor_heap.html). See [Legacy Functionality](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#legacy-descriptor-sets) for more information.

```c
// Provided by VK_EXT_descriptor_buffer with VK_KHR_acceleration_structure or VK_NV_ray_tracing
typedef struct VkAccelerationStructureCaptureDescriptorDataInfoEXT {
    VkStructureType               sType;
    const void*                   pNext;
    VkAccelerationStructureKHR    accelerationStructure;
    VkAccelerationStructureNV     accelerationStructureNV;
} VkAccelerationStructureCaptureDescriptorDataInfoEXT;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `accelerationStructure` is the `VkAccelerationStructureKHR` handle of the acceleration structure to get opaque capture data for.
- `accelerationStructureNV` is the `VkAccelerationStructureNV` handle of the acceleration structure to get opaque capture data for.

### Valid Usage

- If `accelerationStructure` is not [VK\_NULL\_HANDLE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NULL_HANDLE.html) then `accelerationStructure` **must** have been created with [VK\_ACCELERATION\_STRUCTURE\_CREATE\_DESCRIPTOR\_BUFFER\_CAPTURE\_REPLAY\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureCreateFlagBitsKHR.html) set in [VkAccelerationStructureCreateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureCreateInfoKHR.html)::`createFlags`
- If `accelerationStructureNV` is not [VK\_NULL\_HANDLE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NULL_HANDLE.html) then `accelerationStructureNV` **must** have been created with [VK\_ACCELERATION\_STRUCTURE\_CREATE\_DESCRIPTOR\_BUFFER\_CAPTURE\_REPLAY\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureCreateFlagBitsKHR.html) set in [VkAccelerationStructureCreateInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureCreateInfoNV.html)::`info.flags`
- If `accelerationStructure` is not [VK\_NULL\_HANDLE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NULL_HANDLE.html) then `accelerationStructureNV` **must** be [VK\_NULL\_HANDLE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NULL_HANDLE.html)
- If `accelerationStructureNV` is not [VK\_NULL\_HANDLE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NULL_HANDLE.html) then `accelerationStructure` **must** be [VK\_NULL\_HANDLE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NULL_HANDLE.html)
- If the [`accelerationStructure`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-accelerationStructure) feature is not enabled, `accelerationStructure` **must** be [VK\_NULL\_HANDLE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NULL_HANDLE.html)
- If the `VK_NV_ray_tracing extension` is not enabled, then `accelerationStructureNV` **must** be [VK\_NULL\_HANDLE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NULL_HANDLE.html)

## See Also

[VK\_EXT\_descriptor\_buffer](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_descriptor_buffer.html), [VK\_KHR\_acceleration\_structure](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_acceleration_structure.html), [VK\_NV\_ray\_tracing](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_ray_tracing.html), [VkAccelerationStructureKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureKHR.html), [VkAccelerationStructureNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureNV.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkGetAccelerationStructureOpaqueCaptureDescriptorDataEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetAccelerationStructureOpaqueCaptureDescriptorDataEXT.html)
