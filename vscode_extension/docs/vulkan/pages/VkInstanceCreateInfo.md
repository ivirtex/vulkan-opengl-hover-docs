[**VkInstanceCreateInfo**](https://docs.vulkan.org/refpages/latest/refpages/source/VkInstanceCreateInfo.html) — Structure specifying parameters of a newly created instance

The `VkInstanceCreateInfo` structure is defined as:

```c
// Provided by VK_VERSION_1_0
typedef struct VkInstanceCreateInfo {
    VkStructureType sType;
    const void* pNext;
    VkInstanceCreateFlags flags;
    const VkApplicationInfo* pApplicationInfo;
    uint32_t enabledLayerCount;
    const char* const* ppEnabledLayerNames;
    uint32_t enabledExtensionCount;
    const char* const* ppEnabledExtensionNames;
} VkInstanceCreateInfo;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `flags` is a bitmask of [VkInstanceCreateFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkInstanceCreateFlagBits.html) indicating the behavior of the instance.
- `pApplicationInfo` is `NULL` or a pointer to a `VkApplicationInfo` structure. If not `NULL`, this information helps implementations recognize behavior inherent to classes of applications. [VkApplicationInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkApplicationInfo.html) is defined in detail below.
- `enabledLayerCount` is the number of global layers to enable.
- `ppEnabledLayerNames` is a pointer to an array of `enabledLayerCount` null-terminated UTF-8 strings containing the names of layers to enable for the created instance. The layers are loaded in the order they are listed in this array, with the first array element being the closest to the application, and the last array element being the closest to the driver. See the [https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#extendingvulkan-layers](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#extendingvulkan-layers) section for further details.
- `enabledExtensionCount` is the number of global extensions to enable.
- `ppEnabledExtensionNames` is a pointer to an array of `enabledExtensionCount` null-terminated UTF-8 strings containing the names of extensions to enable.

## Description

To capture events that occur while creating or destroying an instance, an application **can** link a [VkDebugReportCallbackCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDebugReportCallbackCreateInfoEXT.html) structure or a [VkDebugUtilsMessengerCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDebugUtilsMessengerCreateInfoEXT.html) structure to the `pNext` chain of the `VkInstanceCreateInfo` structure passed to `vkCreateInstance`. This callback is only valid for the duration of the [vkCreateInstance](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateInstance.html) and the [vkDestroyInstance](https://docs.vulkan.org/refpages/latest/refpages/source/vkDestroyInstance.html) call. Use [vkCreateDebugReportCallbackEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateDebugReportCallbackEXT.html) or [vkCreateDebugUtilsMessengerEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateDebugUtilsMessengerEXT.html) to create persistent callback objects.

An application can add additional drivers by including the [VkDirectDriverLoadingListLUNARG](https://docs.vulkan.org/refpages/latest/refpages/source/VkDirectDriverLoadingListLUNARG.html) structure in the `pNext` chain of the `VkInstanceCreateInfo` structure passed to `vkCreateInstance`.

> [VkDirectDriverLoadingListLUNARG](https://docs.vulkan.org/refpages/latest/refpages/source/VkDirectDriverLoadingListLUNARG.html) allows applications to ship drivers with themselves. Only drivers that are designed to work with it should be used, such as drivers that implement Vulkan in software or that implement Vulkan by translating it to a different API. Any driver that requires installation should not be used, such as hardware drivers.

### Valid Usage

- If the `pNext` chain of `VkInstanceCreateInfo` includes a [VkDebugReportCallbackCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDebugReportCallbackCreateInfoEXT.html) structure, the list of enabled extensions in `ppEnabledExtensionNames` **must** contain `VK_EXT_debug_report`
- If the `pNext` chain of `VkInstanceCreateInfo` includes a [VkDebugUtilsMessengerCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDebugUtilsMessengerCreateInfoEXT.html) structure, the list of enabled extensions in `ppEnabledExtensionNames` **must** contain `VK_EXT_debug_utils`
- If the `pNext` chain includes a [VkExportMetalObjectCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkExportMetalObjectCreateInfoEXT.html) structure, its `exportObjectType` member **must** be either [VK\_EXPORT\_METAL\_OBJECT\_TYPE\_METAL\_DEVICE\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkExportMetalObjectTypeFlagBitsEXT.html) or [VK\_EXPORT\_METAL\_OBJECT\_TYPE\_METAL\_COMMAND\_QUEUE\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkExportMetalObjectTypeFlagBitsEXT.html)
- If `flags` has the [VK\_INSTANCE\_CREATE\_ENUMERATE\_PORTABILITY\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkInstanceCreateFlagBits.html) bit set, the list of enabled extensions in `ppEnabledExtensionNames` **must** contain `VK_KHR_portability_enumeration`
- If the `pNext` chain of `VkInstanceCreateInfo` includes a [VkDirectDriverLoadingListLUNARG](https://docs.vulkan.org/refpages/latest/refpages/source/VkDirectDriverLoadingListLUNARG.html) structure, the list of enabled extensions in `ppEnabledExtensionNames` **must** contain [VK\_LUNARG\_direct\_driver\_loading](https://docs.vulkan.org/refpages/latest/refpages/source/VK_LUNARG_direct_driver_loading.html)
- If the `pNext` chain of `VkInstanceCreateInfo` includes a [VkLayerSettingsCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkLayerSettingsCreateInfoEXT.html) structure, the list of enabled extensions in `ppEnabledExtensionNames` **must** contain [VK\_EXT\_layer\_settings](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_layer_settings.html)
- If the `pNext` chain of `VkInstanceCreateInfo` includes a [VkValidationFeaturesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkValidationFeaturesEXT.html) structure, the list of enabled extensions in `ppEnabledExtensionNames` **must** contain [VK\_EXT\_validation\_features](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_validation_features.html)
- If the `pNext` chain of `VkInstanceCreateInfo` includes a [VkValidationFlagsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkValidationFlagsEXT.html) structure, the list of enabled extensions in `ppEnabledExtensionNames` **must** contain [VK\_EXT\_validation\_flags](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_validation_flags.html)

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkApplicationInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkApplicationInfo.html), [VkInstanceCreateFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkInstanceCreateFlags.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkCreateInstance](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateInstance.html)
