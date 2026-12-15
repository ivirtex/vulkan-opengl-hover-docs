[**vkGetPhysicalDeviceDisplayPropertiesKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceDisplayPropertiesKHR.html) — Query information about the available displays

Various functions are provided for enumerating the available display devices present on a Vulkan physical device. To query information about the available displays, call:

```c
// Provided by VK_KHR_display
VkResult vkGetPhysicalDeviceDisplayPropertiesKHR(
    VkPhysicalDevice physicalDevice,
    uint32_t* pPropertyCount,
    VkDisplayPropertiesKHR* pProperties);
```

## Parameters

- `physicalDevice` is a physical device.
- `pPropertyCount` is a pointer to an integer related to the number of display devices available or queried, as described below.
- `pProperties` is either `NULL` or a pointer to an array of [VkDisplayPropertiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDisplayPropertiesKHR.html) structures.

## Description

If `pProperties` is `NULL`, then the number of display devices available for `physicalDevice` is returned in `pPropertyCount`. Otherwise, `pPropertyCount` **must** point to a variable set by the application to the number of elements in the `pProperties` array, and on return the variable is overwritten with the number of structures actually written to `pProperties`. If the value of `pPropertyCount` is less than the number of display devices for `physicalDevice`, at most `pPropertyCount` structures will be written, and [VK\_INCOMPLETE](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) will be returned instead of [VK\_SUCCESS](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html), to indicate that not all the available properties were returned.

### Return Codes

On success, this command returns

`VK_INCOMPLETE`, `VK_SUCCESS`

On failure, this command returns

`VK_ERROR_OUT_OF_DEVICE_MEMORY`, `VK_ERROR_OUT_OF_HOST_MEMORY`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_KHR\_display](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_display.html), [VkDisplayPropertiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDisplayPropertiesKHR.html), [VkPhysicalDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDevice.html)
