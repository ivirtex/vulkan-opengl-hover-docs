[**vkSetDebugUtilsObjectNameEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/vkSetDebugUtilsObjectNameEXT.html) — Give an application-defined name to an object

An object can be given an application-defined name by calling:

```c
// Provided by VK_EXT_debug_utils
VkResult vkSetDebugUtilsObjectNameEXT(
    VkDevice device,
    const VkDebugUtilsObjectNameInfoEXT* pNameInfo);
```

## Parameters

- `device` is the device that is associated with the named object passed in via `objectHandle`.
- `pNameInfo` is a pointer to a [VkDebugUtilsObjectNameInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDebugUtilsObjectNameInfoEXT.html) structure specifying parameters of the name to set on the object.

### Valid Usage

- `pNameInfo->objectType` **must** not be [VK\_OBJECT\_TYPE\_UNKNOWN](https://docs.vulkan.org/refpages/latest/refpages/source/VkObjectType.html)
- `pNameInfo->objectHandle` **must** not be [VK\_NULL\_HANDLE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NULL_HANDLE.html)
- If `pNameInfo->objectHandle` is the valid handle of an instance-level object, the [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html) identified by `device` **must** be a descendant of the same [VkInstance](https://docs.vulkan.org/refpages/latest/refpages/source/VkInstance.html) as the object identified by `pNameInfo->objectHandle`
- If `pNameInfo->objectHandle` is the valid handle of a physical-device-level object, the [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html) identified by `device` **must** be a descendant of the same [VkPhysicalDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDevice.html) as the object identified by `pNameInfo->objectHandle`
- If `pNameInfo->objectHandle` is the valid handle of a device-level object, that object **must** be a descendant of the [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html) identified by `device`

### Host Synchronization

- Host access to `pNameInfo->objectHandle` **must** be externally synchronized

### Return Codes

On success, this command returns

`VK_SUCCESS`

On failure, this command returns

`VK_ERROR_OUT_OF_DEVICE_MEMORY`, `VK_ERROR_OUT_OF_HOST_MEMORY`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_EXT\_debug\_utils](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_debug_utils.html), [VkDebugUtilsObjectNameInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDebugUtilsObjectNameInfoEXT.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html)
