[**vkGetPhysicalDeviceCooperativeMatrixProperties2EXT**](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceCooperativeMatrixProperties2EXT.html) — Returns properties describing what cooperative matrix types are supported

To enumerate the supported cooperative matrix types and operations, call:

```c
// Provided by VK_EXT_cooperative_matrix_maintenance1
VkResult vkGetPhysicalDeviceCooperativeMatrixProperties2EXT(
    VkPhysicalDevice physicalDevice,
    const VkPhysicalDeviceCooperativeMatrixInfo2EXT* pCooperativeMatrixInfo,
    uint32_t* pPropertyCount,
    VkCooperativeMatrixProperties2EXT* pProperties);
```

## Parameters

- `physicalDevice` is the physical device.
- `pCooperativeMatrixInfo` is a pointer to a [VkPhysicalDeviceCooperativeMatrixInfo2EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceCooperativeMatrixInfo2EXT.html) structure describing which cooperative matrix properties to query.
- `pPropertyCount` is a pointer to an integer related to the number of cooperative matrix properties available or queried.
- `pProperties` is either `NULL` or a pointer to an array of [VkCooperativeMatrixProperties2EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkCooperativeMatrixProperties2EXT.html) structures.

## Description

If `pProperties` is `NULL`, then the number of cooperative matrix properties available is returned in `pPropertyCount`. Otherwise, `pPropertyCount` **must** point to a variable set by the application to the number of elements in the `pProperties` array, and on return the variable is overwritten with the number of structures actually written to `pProperties`. If `pPropertyCount` is less than the number of cooperative matrix properties available, at most `pPropertyCount` structures will be written, and [VK\_INCOMPLETE](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) will be returned instead of [VK\_SUCCESS](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html), to indicate that not all the available cooperative matrix properties were returned.

The implementation **must** not return `pPropertyCount` equal to `0` for the following parameters, when [VkPhysicalDeviceCooperativeMatrixInfo2EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceCooperativeMatrixInfo2EXT.html)::`flags` does not contain [VK\_COOPERATIVE\_MATRIX\_SATURATING\_ACCUMULATION\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkCooperativeMatrixFlagBitsEXT.html):

- `scope` equals [VK\_SCOPE\_SUBGROUP\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkScopeNV.html) and `subgroupSize` is `0`
- `scope` equals [VK\_SCOPE\_SUBGROUP\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkScopeNV.html) and `subgroupSize` is equal to [VkPhysicalDeviceSubgroupProperties](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceSubgroupProperties.html)::`subgroupSize`
- if the [VkPhysicalDeviceCooperativeMatrix2FeaturesNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceCooperativeMatrix2FeaturesNV.html)::`cooperativeMatrixWorkgroupScope` feature is supported: `scope` equals [VK\_SCOPE\_WORKGROUP\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkScopeNV.html), `invocations` is any power of two between [VkPhysicalDeviceSubgroupProperties](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceSubgroupProperties.html)::`subgroupSize` and [`cooperativeMatrixWorkgroupScopeMaxWorkgroupSize`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#limits-cooperativeMatrixWorkgroupScopeMaxWorkgroupSize) inclusive, and `subgroupSize` is either `0` or equal to [VkPhysicalDeviceSubgroupProperties](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceSubgroupProperties.html)::`subgroupSize`

For each of the above required parameters, at least one property **must** be returned for each of the following combinations of component types:

- `AType` and `BType` are [VK\_COMPONENT\_TYPE\_FLOAT16\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkComponentTypeNV.html), `CType` and `ResultType` are either both [VK\_COMPONENT\_TYPE\_FLOAT16\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkComponentTypeNV.html) or both [VK\_COMPONENT\_TYPE\_FLOAT32\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkComponentTypeNV.html)
- `AType` and `BType` are [VK\_COMPONENT\_TYPE\_UINT8\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkComponentTypeNV.html), `CType` and `ResultType` are either both [VK\_COMPONENT\_TYPE\_UINT32\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkComponentTypeNV.html) or both [VK\_COMPONENT\_TYPE\_SINT32\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkComponentTypeNV.html)
- `AType` and `BType` are [VK\_COMPONENT\_TYPE\_SINT8\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkComponentTypeNV.html), `CType` and `ResultType` are [VK\_COMPONENT\_TYPE\_SINT32\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkComponentTypeNV.html)

### Valid Usage

- The [`cooperativeMatrixProperties2`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-cooperativeMatrixProperties2EXT) feature **must** be supported by `physicalDevice`

### Return Codes

On success, this command returns

`VK_INCOMPLETE`, `VK_SUCCESS`

On failure, this command returns

`VK_ERROR_OUT_OF_DEVICE_MEMORY`, `VK_ERROR_OUT_OF_HOST_MEMORY`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_EXT\_cooperative\_matrix\_maintenance1](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_cooperative_matrix_maintenance1.html), [VkCooperativeMatrixProperties2EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkCooperativeMatrixProperties2EXT.html), [VkPhysicalDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDevice.html), [VkPhysicalDeviceCooperativeMatrixInfo2EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceCooperativeMatrixInfo2EXT.html)
