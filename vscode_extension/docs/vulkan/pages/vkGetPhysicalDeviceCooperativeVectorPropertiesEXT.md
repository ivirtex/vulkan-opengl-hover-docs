[**vkGetPhysicalDeviceCooperativeVectorPropertiesEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceCooperativeVectorPropertiesEXT.html) — Returns properties describing what cooperative vector types are supported

To enumerate the supported cooperative vector type combinations, call:

```c
// Provided by VK_EXT_cooperative_vector
VkResult vkGetPhysicalDeviceCooperativeVectorPropertiesEXT(
    VkPhysicalDevice physicalDevice,
    uint32_t* pPropertyCount,
    VkCooperativeVectorPropertiesEXT* pProperties);
```

```c
// Provided by VK_NV_cooperative_vector
// Equivalent to vkGetPhysicalDeviceCooperativeVectorPropertiesEXT
VkResult vkGetPhysicalDeviceCooperativeVectorPropertiesNV(
    VkPhysicalDevice physicalDevice,
    uint32_t* pPropertyCount,
    VkCooperativeVectorPropertiesEXT* pProperties);
```

## Parameters

- `physicalDevice` is the physical device.
- `pPropertyCount` is a pointer to an integer related to the number of cooperative vector properties available or queried.
- `pProperties` is either `NULL` or a pointer to an array of [VkCooperativeVectorPropertiesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkCooperativeVectorPropertiesEXT.html) structures.

## Description

If `pProperties` is `NULL`, then the number of cooperative vector properties available is returned in `pPropertyCount`. Otherwise, `pPropertyCount` **must** point to a variable set by the user to the number of elements in the `pProperties` array, and on return the variable is overwritten with the number of structures actually written to `pProperties`. If `pPropertyCount` is less than the number of cooperative vector properties available, at most `pPropertyCount` structures will be written, and [VK\_INCOMPLETE](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) will be returned instead of [VK\_SUCCESS](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html), to indicate that not all the available cooperative vector properties were returned.

### Return Codes

On success, this command returns

`VK_INCOMPLETE`, `VK_SUCCESS`

On failure, this command returns

`VK_ERROR_OUT_OF_DEVICE_MEMORY`, `VK_ERROR_OUT_OF_HOST_MEMORY`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_EXT\_cooperative\_vector](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_cooperative_vector.html), [VK\_NV\_cooperative\_vector](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_cooperative_vector.html), [VkCooperativeVectorPropertiesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkCooperativeVectorPropertiesEXT.html), [VkPhysicalDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDevice.html)
