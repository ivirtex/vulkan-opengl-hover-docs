[**vkSetDebugUtilsObjectTagEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/vkSetDebugUtilsObjectTagEXT.html) — Attach arbitrary data to an object

```c
// Provided by VK_EXT_debug_utils
VkResult vkSetDebugUtilsObjectTagEXT(
    VkDevice device,
    const VkDebugUtilsObjectTagInfoEXT* pTagInfo);
```

## Parameters

- `device` is the device that created the object.
- `pTagInfo` is a pointer to a [VkDebugUtilsObjectTagInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDebugUtilsObjectTagInfoEXT.html) structure specifying parameters of the tag to attach to the object.

### Valid Usage

- If `pTagInfo->objectHandle` is the valid handle of an instance-level object, the [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html) identified by `device` **must** be a descendent of the same [VkInstance](https://docs.vulkan.org/refpages/latest/refpages/source/VkInstance.html) as the object identified by `pTagInfo->objectHandle`
- If `pTagInfo->objectHandle` is the valid handle of a physical-device-level object, the [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html) identified by `device` **must** be a descendant of the same [VkPhysicalDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDevice.html) as the object identified by `pTagInfo->objectHandle`
- If `pTagInfo->objectHandle` is the valid handle of a device-level object, that object **must** be a descendent of the [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html) identified by `device`

### Return Codes

On success, this command returns

`VK_SUCCESS`

On failure, this command returns

`VK_ERROR_OUT_OF_DEVICE_MEMORY`, `VK_ERROR_OUT_OF_HOST_MEMORY`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_EXT\_debug\_utils](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_debug_utils.html), [VkDebugUtilsObjectTagInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDebugUtilsObjectTagInfoEXT.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html)
