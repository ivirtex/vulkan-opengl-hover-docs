[**VkValidationCacheHeaderVersionEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkValidationCacheHeaderVersionEXT.html) — Encode validation cache version

Possible values of the second group of four bytes in the header returned by [vkGetValidationCacheDataEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetValidationCacheDataEXT.html), encoding the validation cache version, are:

```c
// Provided by VK_EXT_validation_cache
typedef enum VkValidationCacheHeaderVersionEXT {
    VK_VALIDATION_CACHE_HEADER_VERSION_ONE_EXT = 1,
} VkValidationCacheHeaderVersionEXT;
```

## Description

- [VK\_VALIDATION\_CACHE\_HEADER\_VERSION\_ONE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkValidationCacheHeaderVersionEXT.html) specifies version one of the validation cache.

## See Also

[VK\_EXT\_validation\_cache](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_validation_cache.html), [vkCreateValidationCacheEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateValidationCacheEXT.html), [vkGetValidationCacheDataEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetValidationCacheDataEXT.html)
