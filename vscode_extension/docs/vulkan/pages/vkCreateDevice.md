[**vkCreateDevice**](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateDevice.html) — Create a new device instance

A logical device is created as a *connection* to a physical device. To create a logical device, call:

```c
// Provided by VK_VERSION_1_0
VkResult vkCreateDevice(
    VkPhysicalDevice physicalDevice,
    const VkDeviceCreateInfo* pCreateInfo,
    const VkAllocationCallbacks* pAllocator,
    VkDevice* pDevice);
```

## Parameters

- `physicalDevice` **must** be one of the device handles returned from a call to `vkEnumeratePhysicalDevices` (see [Physical Device Enumeration](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#devsandqueues-physical-device-enumeration)).
- `pCreateInfo` is a pointer to a [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html) structure containing information about how to create the device.
- `pAllocator` controls host memory allocation as described in the [Memory Allocation](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#memory-allocation) chapter.
- `pDevice` is a pointer to a handle in which the created [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html) is returned.

## Description

`vkCreateDevice` verifies that extensions and features requested in the `ppEnabledExtensionNames` and `pEnabledFeatures` members of `pCreateInfo`, respectively, are supported by the implementation. If any requested extension is not supported, `vkCreateDevice` **must** return [VK\_ERROR\_EXTENSION\_NOT\_PRESENT](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html). If any requested feature is not supported, `vkCreateDevice` **must** return [VK\_ERROR\_FEATURE\_NOT\_PRESENT](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html). Support for extensions **can** be checked before creating a device by querying [vkEnumerateDeviceExtensionProperties](https://docs.vulkan.org/refpages/latest/refpages/source/vkEnumerateDeviceExtensionProperties.html). Support for features **can** similarly be checked by querying [vkGetPhysicalDeviceFeatures](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceFeatures.html).

After verifying and enabling the extensions the `VkDevice` object is created and returned to the application.

Multiple logical devices **can** be created from the same physical device. Logical device creation **may** fail due to lack of device-specific resources (in addition to other errors). If that occurs, `vkCreateDevice` will return [VK\_ERROR\_TOO\_MANY\_OBJECTS](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html).

### Valid Usage

- All [required device extensions](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#extendingvulkan-extensions-extensiondependencies) for each extension in the [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html)::`ppEnabledExtensionNames` list **must** also be present in that list
- All [required instance extensions](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#extendingvulkan-extensions-extensiondependencies) for each extension in the [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html)::`ppEnabledExtensionNames` list **must** have been enabled when the [VkInstance](https://docs.vulkan.org/refpages/latest/refpages/source/VkInstance.html) that `physicalDevice` was retrieved from was created

### Return Codes

On success, this command returns

`VK_SUCCESS`

On failure, this command returns

`VK_ERROR_DEVICE_LOST`, `VK_ERROR_EXTENSION_NOT_PRESENT`, `VK_ERROR_FEATURE_NOT_PRESENT`, `VK_ERROR_INITIALIZATION_FAILED`, `VK_ERROR_OUT_OF_DEVICE_MEMORY`, `VK_ERROR_OUT_OF_HOST_MEMORY`, `VK_ERROR_TOO_MANY_OBJECTS`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkAllocationCallbacks](https://docs.vulkan.org/refpages/latest/refpages/source/VkAllocationCallbacks.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html), [VkPhysicalDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDevice.html)
