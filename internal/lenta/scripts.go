package lenta

const sharedJSHelpers = `
    /**
     * Извлечение значения куки по имени.
     */
    const getCookie = (name) => {
        try {
            const value = "; " + document.cookie;
            const parts = value.split("; " + name + "=");
            if (parts.length === 2) return parts.pop().split(";").shift();
        } catch (e) {
            console.error('Error getting cookie:', e);
        }
        return null;
    };

    /**
     * Сбор авторизационных данных и токенов сессии из контекста страницы.
     */
    const getLentaAuth = async () => {
        let deviceId = getCookie('Utk_DvcGuid');
        if (!deviceId) {
            console.log('⚠️ Utk_DvcGuid cookie not found, using fallback');
            deviceId = "611df20e-d2a1-c7cd-8cee-f2347c821550";
        }
        
        const experiments = localStorage.getItem('GrowthBook_Cookie_Experiments') || "";
        
        let siteSessionId = "";
        try {
            const fullId = localStorage.getItem('flockapi::siteSessionId');
            if (fullId) {
                siteSessionId = fullId.split('-').slice(0, 5).join('-');
            }
        } catch (e) {
            console.error('Error getting siteSessionId:', e);
        }

        console.log('🔄 Requesting Session Token from sessionGet...');
        try {
            const sRes = await fetch("https://lenta.com/api/rest/sessionGet", {
                "method": "POST",
                "headers": { "content-type": "application/x-www-form-urlencoded" },
                "body": "request=" + JSON.stringify({
                    "Head": {
                        "MarketingPartnerKey": "mp300-b1de0bac2c257f3257bf5ef2eea4ecbc",
                        "Version": "web-12.0.576",
                        "Client": "angular_web_0.0.2",
                        "Method": "sessionGet",
                        "DeviceId": deviceId,
                        "Domain": "moscow"
                    },
                    "Body": {}
                }),
                "credentials": "include"
            });
            
            if (!sRes.ok) {
                const text = await sRes.text();
                throw new Error('sessionGet failed: ' + sRes.status + ' ' + text);
            }
            
            const sJson = await sRes.json();
            if (!sJson.Body || !sJson.Body.SessionToken) {
                throw new Error('Session token not found in response');
            }
            
            console.log('✅ Session Token obtained');
            return {
                token: sJson.Body.SessionToken,
                deviceId,
                experiments,
                siteSessionId
            };
        } catch (e) {
            console.error('❌ fetch(sessionGet) failed:', e);
            throw e;
        }
    };

    /**
     * Манипуляция состоянием магазина и адреса доставки.
     * Обновляет куки и синхронизирует состояние через API-gateway.
     */
    const setLentaStore = async (store) => {
        const alias = store.alias;
        const internalId = parseInt(store.id);
        const address = store.addressFull;
        const regionId = parseInt(store.regionId);

        const auth = await getLentaAuth();
        
        // Подготовка структуры MissionAddressMode для куки.
        const mission = {
            "t": "pickup",
            "ids": false,
            "ma": {
                "i": internalId,
                "a": alias,
                "t": "ТК" + alias.replace(/^0+/, ''),
                "af": address,
                "ri": regionId,
                "mt": "HM",
                "s": false
            }
        };
        const cookieValue = encodeURIComponent(JSON.stringify(mission));

        // Установка необходимых кук для сохранения контекста сессии.
        document.cookie = "SelectedStore=" + alias + "; domain=.lenta.com; path=/";
        document.cookie = "App_Cache_MissionAddressMode=" + cookieValue + "; domain=.lenta.com; path=/";
        document.cookie = "App_Cache_CitySlug=city; domain=.lenta.com; path=/";

        // Синхронизация режима доставки с бэкендом.
        const modeRes = await fetch("https://lenta.com/api-gateway/v1/delivery/mode/set", {
            "method": "POST",
            "headers": {
                "accept": "application/json",
                "content-type": "application/json",
                "client": "angular_web_0.0.2",
                "sessiontoken": auth.token,
                "deviceid": auth.deviceId,
                "experiments": auth.experiments,
                "x-delivery-mode": "pickup",
                "x-device-id": auth.deviceId,
                "x-device-os": "Web",
                "x-device-os-version": "12.4.8",
                "x-device-web-platform": "desktop_web",
                "x-domain": "moscow",
                "x-platform": "omniweb",
                "x-retail-brand": "lo",
                "x-user-session-id": auth.siteSessionId
            },
            "body": JSON.stringify({
                "type": "pickup",
                "storeId": internalId
            }),
            "credentials": "include"
        });

        if (!modeRes.ok) {
            const err = await modeRes.text();
            throw new Error("api-gateway mode/set failed: " + modeRes.status + " " + err);
        }

        return true;
    };
`
